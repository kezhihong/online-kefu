// Package ws 跨节点转发模块 — 通过 HTTP 在 message-service 节点间转发消息。
//
// 当消息目标用户不在本节点时，Forwarder 将完整的 WSMessage 通过 HTTP POST
// 发送到目标节点，目标节点的 HTTP handler 接收后推送给本地客户端。
//
// 优化要点：
//   - 批量缓冲：5ms 或攒满 20 条消息后批量发送，减少 HTTP 往返
//   - Transport 调优：10 空闲连接/主机，90s 保活，TCP keep-alive
//   - Worker 池：固定 4 个 sender goroutine 替代每次 go func()
package ws

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/goccy/go-json"
	"github.com/zeromicro/go-zero/core/logx"
)

// ========================== 转发消息结构体 ==========================

// ForwardMessageReq 跨节点转发请求体（单条消息）。
// 发送节点将完整的 WSMessage JSON 打包，目标节点收到后直接推送给本地客户端。
type ForwardMessageReq struct {
	TargetClientID int64           `json:"target_client_id"` // 目标客户端 ID
	RawMessage     json.RawMessage `json:"raw_message"`      // 完整 WSMessage JSON，目标端零编码
}

// ForwardBatchReq 跨节点批量转发请求体。
// 将多条消息打包到一次 HTTP POST，减少往返次数。
// 每条消息独立指定目标和内容，支持同一节点上不同客户端的混合转发。
type ForwardBatchReq struct {
	Messages []ForwardMessageReq `json:"messages"`
}

// ========================== Forwarder 客户端 ==========================

const (
	// batchSize 批量发送阈值：攒满此数量的消息后立即刷新
	batchSize = 20
	// batchFlushInterval 批量发送定时刷新间隔
	batchFlushInterval = 5 * time.Millisecond
	// forwardWorkers 转发 worker 数量
	forwardWorkers = 4
	// forwardChSize 转发 channel 缓冲大小
	forwardChSize = 512
)

// forwardJob 单条转发任务，从 sendOrForward 投递到 worker 池。
type forwardJob struct {
	targetNodeAddr string
	targetClientID int64
	rawMsg         []byte
}

// Forwarder 跨节点消息转发客户端。
// 通过 HTTP 向其他 message-service 节点发送转发请求。
// 内部使用批量缓冲 + worker 池减少 goroutine 分配和 HTTP 往返。
type Forwarder struct {
	httpClient *http.Client
	selfNodeID string // 当前节点 ID（避免自己转发给自己）
	selfAddr   string // 当前节点内部通信地址

	// 批量缓冲：key=nodeAddr, value=积压消息列表
	mu      sync.Mutex
	batches map[string][]ForwardMessageReq

	// 转发 worker 池
	jobCh  chan forwardJob
	stopCh chan struct{}
	wg     sync.WaitGroup
}

// tunedTransport 返回针对内部转发场景调优的 HTTP Transport。
//
// 默认 http.DefaultTransport 仅有 2 个空闲连接/主机，高并发转发时
// 频繁建立新连接。调优后 10 空闲连接/主机 + 90s 保活 + TCP keep-alive，
// 大幅减少连接建立开销。
func tunedTransport() *http.Transport {
	return &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout:   3 * time.Second,
			KeepAlive: 60 * time.Second, // TCP keep-alive
		}).DialContext,
		MaxIdleConns:          200,              // 全局最大空闲连接
		MaxIdleConnsPerHost:   10,               // 每主机最大空闲连接（默认 2 → 10）
		MaxConnsPerHost:       50,               // 每主机最大连接数上限
		IdleConnTimeout:       90 * time.Second, // 空闲连接保活时间
		TLSHandshakeTimeout:   3 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DisableCompression:    true, // 转发消息已序列化，无需压缩
	}
}

// NewForwarder 创建转发客户端并启动批量发送循环和 worker 池。
// selfNodeID: 当前节点 ID，如 "msg-node-1"
// selfAddr: 当前节点内部 HTTP 地址，如 "msg-node-1:8882"
func NewForwarder(selfNodeID, selfAddr string) *Forwarder {
	f := &Forwarder{
		httpClient: &http.Client{
			Timeout:   5 * time.Second,
			Transport: tunedTransport(),
		},
		selfNodeID: selfNodeID,
		selfAddr:   selfAddr,
		batches:    make(map[string][]ForwardMessageReq),
		jobCh:      make(chan forwardJob, forwardChSize),
		stopCh:     make(chan struct{}),
	}

	// 启动批量刷新协程
	f.wg.Add(1)
	go f.batchFlushLoop()

	// 启动转发 worker 池
	for i := 0; i < forwardWorkers; i++ {
		f.wg.Add(1)
		go f.worker()
	}

	logx.Infow("Forwarder started",
		logx.Field("workers", forwardWorkers),
		logx.Field("batch_size", batchSize),
		logx.Field("batch_flush_interval_ms", batchFlushInterval.Milliseconds()))
	return f
}

// Stop 停止转发器：刷新残留批量消息，关闭 worker 池。
func (f *Forwarder) Stop() {
	close(f.stopCh)
	f.wg.Wait()

	// 刷新所有积压消息
	f.flushAll()
}

// SetPeers 设置其他节点地址列表，用于批量广播场景。
func (f *Forwarder) SetPeers(addrs []string) {
	// 当前版本通过 RouteTable 动态发现节点，Peers 仅用于日志/监控预留。
	logx.Infow("Forwarder peers configured", logx.Field("count", len(addrs)))
}

// ForwardAsync 异步转发消息到目标节点的指定客户端。
// 内部投递到 worker 池，不阻塞调用方。
// 主入口 — 由 hub.sendOrForward 调用。
func (f *Forwarder) ForwardAsync(targetNodeAddr string, targetClientID int64, rawMsg []byte) {
	if f == nil {
		return
	}
	if targetNodeAddr == f.selfAddr {
		return
	}

	select {
	case f.jobCh <- forwardJob{
		targetNodeAddr: targetNodeAddr,
		targetClientID: targetClientID,
		rawMsg:         rawMsg,
	}:
	default:
		// Worker 池全忙，降级同步发送
		go f.forwardImmediate(targetNodeAddr, targetClientID, rawMsg)
	}
}

// worker 从 jobCh 读取转发任务，累积到批量缓冲区。
func (f *Forwarder) worker() {
	defer f.wg.Done()
	for {
		select {
		case job := <-f.jobCh:
			f.addToBatch(job.targetNodeAddr, job.targetClientID, job.rawMsg)
		case <-f.stopCh:
			// 退出前清空 channel 中的残留任务
			for {
				select {
				case job := <-f.jobCh:
					f.addToBatch(job.targetNodeAddr, job.targetClientID, job.rawMsg)
				default:
					return
				}
			}
		}
	}
}

// addToBatch 将单条消息加入批量缓冲区，达到阈值则立即刷新该目标节点的批次。
func (f *Forwarder) addToBatch(nodeAddr string, targetClientID int64, rawMsg []byte) {
	f.mu.Lock()
	f.batches[nodeAddr] = append(f.batches[nodeAddr], ForwardMessageReq{
		TargetClientID: targetClientID,
		RawMessage:     rawMsg,
	})
	count := len(f.batches[nodeAddr])
	// 快照当前批次的引用，避免在锁内做 HTTP 调用
	needFlush := count >= batchSize
	var batch []ForwardMessageReq
	if needFlush {
		batch = f.batches[nodeAddr]
		delete(f.batches, nodeAddr)
	}
	f.mu.Unlock()

	if needFlush {
		f.flushBatch(nodeAddr, batch)
	}
}

// batchFlushLoop 定时刷新所有积压的批量缓冲区，保证消息延迟上界。
func (f *Forwarder) batchFlushLoop() {
	defer f.wg.Done()
	ticker := time.NewTicker(batchFlushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			f.flushAll()
		case <-f.stopCh:
			return
		}
	}
}

// flushAll 刷新所有目标节点的积压批次。
func (f *Forwarder) flushAll() {
	f.mu.Lock()
	if len(f.batches) == 0 {
		f.mu.Unlock()
		return
	}
	// 快照当前所有批次
	toFlush := f.batches
	f.batches = make(map[string][]ForwardMessageReq)
	f.mu.Unlock()

	for nodeAddr, batch := range toFlush {
		if len(batch) > 0 {
			f.flushBatch(nodeAddr, batch)
		}
	}
}

// flushBatch 将一批消息发送到目标节点。
// 单条消息直接走单消息端点（减少序列化层级），多条走批量端点。
func (f *Forwarder) flushBatch(nodeAddr string, batch []ForwardMessageReq) {
	if len(batch) == 0 {
		return
	}

	ctx := context.Background()

	if len(batch) == 1 {
		// 单条消息：直接用单消息端点，减少一层嵌套序列化
		f.forwardImmediate(nodeAddr, batch[0].TargetClientID, batch[0].RawMessage)
		return
	}

	// 多条消息：走批量端点
	req := ForwardBatchReq{Messages: batch}
	body, err := json.Marshal(req)
	if err != nil {
		logx.Errorw("flushBatch: marshal failed",
			logx.Field("node", nodeAddr),
			logx.Field("count", len(batch)),
			logx.Field("err", err))
		return
	}

	url := fmt.Sprintf("http://%s/internal/forward/batch", nodeAddr)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		logx.Errorw("flushBatch: create request failed",
			logx.Field("node", nodeAddr),
			logx.Field("err", err))
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := f.httpClient.Do(httpReq)
	if err != nil {
		logx.Errorw("flushBatch: HTTP failed",
			logx.Field("node", nodeAddr),
			logx.Field("count", len(batch)),
			logx.Field("err", err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		logx.Errorw("flushBatch: non-OK response",
			logx.Field("node", nodeAddr),
			logx.Field("status", resp.StatusCode),
			logx.Field("body", string(respBody)))
		return
	}

	logx.Debugw("flushBatch: success",
		logx.Field("node", nodeAddr),
		logx.Field("count", len(batch)))
}

// forwardImmediate 立即发送单条消息（降级路径或批量发送单条消息时使用）。
func (f *Forwarder) forwardImmediate(nodeAddr string, targetClientID int64, rawMsg []byte) {
	req := ForwardMessageReq{
		TargetClientID: targetClientID,
		RawMessage:     rawMsg,
	}
	body, err := json.Marshal(req)
	if err != nil {
		logx.Errorw("forwardImmediate: marshal failed",
			logx.Field("node", nodeAddr),
			logx.Field("err", err))
		return
	}

	ctx := context.Background()
	url := fmt.Sprintf("http://%s/internal/forward/message", nodeAddr)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		logx.Errorw("forwardImmediate: create request failed",
			logx.Field("node", nodeAddr),
			logx.Field("err", err))
		return
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := f.httpClient.Do(httpReq)
	if err != nil {
		logx.Errorw("forwardImmediate: HTTP failed",
			logx.Field("node", nodeAddr),
			logx.Field("target_client", targetClientID),
			logx.Field("err", err))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		logx.Errorw("forwardImmediate: non-OK response",
			logx.Field("node", nodeAddr),
			logx.Field("status", resp.StatusCode),
			logx.Field("body", string(respBody)))
		return
	}
}

// ForwardToNode 同步转发单条消息（供外部直接调用，不走批量缓冲）。
func (f *Forwarder) ForwardToNode(ctx context.Context, targetNodeAddr string, targetClientID int64, rawMsg []byte) error {
	if f == nil {
		return nil
	}
	if targetNodeAddr == f.selfAddr {
		return nil
	}

	req := ForwardMessageReq{
		TargetClientID: targetClientID,
		RawMessage:     rawMsg,
	}
	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshal forward request: %w", err)
	}

	url := fmt.Sprintf("http://%s/internal/forward/message", targetNodeAddr)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create forward request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := f.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("forward to node %s: %w", targetNodeAddr, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("forward to node %s returned status %d: %s", targetNodeAddr, resp.StatusCode, string(respBody))
	}

	return nil
}

// ForwardToMultiple 将原始消息转发到多个客户端的各自节点（同步版本，用于低频通知）。
func (f *Forwarder) ForwardToMultiple(ctx context.Context, nodeClientMap map[string][]int64, rawMsg []byte) {
	if f == nil || len(nodeClientMap) == 0 {
		return
	}

	for nodeAddr, clientIDs := range nodeClientMap {
		if nodeAddr == f.selfAddr {
			continue
		}
		for _, cid := range clientIDs {
			f.ForwardAsync(nodeAddr, cid, rawMsg)
		}
	}
}

// ========================== 转发接收 Handler ==========================

// ForwardHandler 处理来自其他节点的转发请求。
type ForwardHandler struct {
	hub *Hub
}

// NewForwardHandler 创建转发接收处理器。
func NewForwardHandler(hub *Hub) *ForwardHandler {
	return &ForwardHandler{hub: hub}
}

// HandleForwardMessage 处理 /internal/forward/message 请求（单条消息）。
func (h *ForwardHandler) HandleForwardMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req ForwardMessageReq
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if req.TargetClientID == 0 {
		http.Error(w, "missing target_client_id", http.StatusBadRequest)
		return
	}

	h.hub.SendRawToClient(req.TargetClientID, req.RawMessage)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"ok":true}`))
}

// HandleForwardBatch 处理 /internal/forward/batch 请求（批量消息）。
// 解析 messages 数组，逐条投递给本地客户端。
func (h *ForwardHandler) HandleForwardBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req ForwardBatchReq
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	for _, msg := range req.Messages {
		if msg.TargetClientID == 0 {
			continue
		}
		h.hub.SendRawToClient(msg.TargetClientID, msg.RawMessage)
	}

	logx.Debugw("ForwardHandler: batch delivered",
		logx.Field("count", len(req.Messages)))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"ok":true}`))
}

// ========================== NodeInfo 节点信息 ==========================

// NodeInfo 节点信息，用于服务发现。
type NodeInfo struct {
	NodeID   string `json:"node_id"`
	NodeAddr string `json:"node_addr"` // 内部通信地址 host:port
}

// RegisterNode 将当前节点信息注册到 Redis，供其他节点发现。
func RegisterNode(ctx context.Context, rds interface {
	SetexCtx(ctx context.Context, key string, value string, seconds int) error
}, nodeInfo NodeInfo, ttl time.Duration) error {
	key := fmt.Sprintf("msg:nodes:%s", nodeInfo.NodeID)
	data, _ := json.Marshal(nodeInfo)
	return rds.SetexCtx(ctx, key, string(data), int(ttl.Seconds()))
}
