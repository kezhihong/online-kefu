// Package ws gRPC 跨节点转发实现。
//
// 节点间通过 gRPC bidirectional stream 建立长连接，所有转发消息在一条 TCP 连接上
// 双向流转。相比 HTTP 批量转发：
//   - 零连接建立开销（持久流复用）
//   - 零 JSON 信封序列化（protobuf 二进制编码）
//   - HTTP/2 多路复用 + 内置流控
//   - 自动重连 + 指数退避
package ws

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"message/internal/ws/pb"

	"github.com/goccy/go-json"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

// ========================== gRPC 服务端 ==========================

// GrpcForwardServer 实现 pb.MessageForwardServer 接口。
// 接收来自其他节点的 ForwardStream 请求，将消息投递给本地 Hub 客户端。
type GrpcForwardServer struct {
	pb.UnimplementedMessageForwardServer
	hub *Hub
}

// NewGrpcForwardServer 创建 gRPC 转发服务端。
func NewGrpcForwardServer(hub *Hub) *GrpcForwardServer {
	return &GrpcForwardServer{hub: hub}
}

// ForwardStream 双向流 RPC：接收对端节点发来的消息，投递到本地客户端。
// 每条消息投递后立即返回 ack，对端可根据 ok 字段判断是否需要重试。
func (s *GrpcForwardServer) ForwardStream(stream pb.MessageForward_ForwardStreamServer) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return nil // 对端正常关闭流
		}
		if err != nil {
			logx.Debugw("gRPC ForwardStream recv closed",
				logx.Field("err", err))
			return err
		}

		// 直接投递给本地客户端（零二次编码）
		s.hub.SendRawToClient(req.TargetClientId, req.RawMessage)

		// 返回 ack
		if err := stream.Send(&pb.ForwardResponse{Ok: true}); err != nil {
			logx.Debugw("gRPC ForwardStream send ack failed",
				logx.Field("target_client", req.TargetClientId),
				logx.Field("err", err))
			return err
		}
	}
}

// ========================== gRPC 客户端 ==========================

const (
	grpcReconnectBase = 500 * time.Millisecond // 重连基础间隔
	grpcReconnectMax  = 30 * time.Second       // 重连最大间隔
)

// grpcPeerStream 到单个对端节点的双向流连接。
type grpcPeerStream struct {
	nodeAddr string
	conn     *grpc.ClientConn
	stream   pb.MessageForward_ForwardStreamClient
	sendMu   sync.Mutex // 保护 stream.Send，gRPC stream 不支持并发 Send
}

// GrpcForwarder 管理到所有对端节点的 gRPC 双向流。
// 每条流背后是一条 HTTP/2 TCP 连接，所有转发消息复用此连接。
type GrpcForwarder struct {
	selfNodeID string
	selfAddr   string
	hub        *Hub

	mu      sync.RWMutex
	streams map[string]*grpcPeerStream // nodeAddr → active stream

	stopCh chan struct{}
	wg     sync.WaitGroup
}

// NewGrpcForwarder 创建 gRPC 转发客户端。
// 不预连节点 — 连接在首次 SendAsync 时按需建立（lazy connect）。
func NewGrpcForwarder(selfNodeID, selfAddr string, hub *Hub) *GrpcForwarder {
	return &GrpcForwarder{
		selfNodeID: selfNodeID,
		selfAddr:   selfAddr,
		hub:        hub,
		streams:    make(map[string]*grpcPeerStream),
		stopCh:     make(chan struct{}),
	}
}

// dialOptions 返回针对内部转发场景调优的 gRPC dial 选项。
func dialOptions() []grpc.DialOption {
	return []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff:           backoff.DefaultConfig,
			MinConnectTimeout: 2 * time.Second,
		}),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                15 * time.Second,
			Timeout:             5 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(2*1024*1024), // 2MB
			grpc.MaxCallSendMsgSize(2*1024*1024),
		),
	}
}

// connectToPeer 建立到指定节点的 gRPC 双向流，失败时指数退避重连。
// 在独立 goroutine 中运行，确保流断开后自动恢复。
func (g *GrpcForwarder) connectToPeer(nodeAddr string) {
	if nodeAddr == "" || nodeAddr == g.selfAddr {
		return
	}

	g.mu.RLock()
	_, exists := g.streams[nodeAddr]
	g.mu.RUnlock()
	if exists {
		return
	}

	g.wg.Add(1)
	go func() {
		defer g.wg.Done()

		backoffDur := grpcReconnectBase
		for {
			select {
			case <-g.stopCh:
				return
			default:
			}

			peer, err := g.dialPeer(nodeAddr)
			if err != nil {
				logx.Infow("gRPC dial peer failed, retrying",
					logx.Field("node", nodeAddr),
					logx.Field("backoff", backoffDur),
					logx.Field("err", err))
				select {
				case <-time.After(backoffDur):
				case <-g.stopCh:
					return
				}
				backoffDur *= 2
				if backoffDur > grpcReconnectMax {
					backoffDur = grpcReconnectMax
				}
				continue
			}

			backoffDur = grpcReconnectBase

			g.mu.Lock()
			g.streams[nodeAddr] = peer
			g.mu.Unlock()

			logx.Infow("gRPC stream connected to peer",
				logx.Field("node", nodeAddr))

			// 阻塞读取对端 ack（保持流活跃 + 检测断开）
			g.readLoop(peer)

			// 流断开，清理
			g.mu.Lock()
			delete(g.streams, nodeAddr)
			g.mu.Unlock()

			peer.conn.Close()
			logx.Infow("gRPC stream disconnected, reconnecting",
				logx.Field("node", nodeAddr))
		}
	}()
}

// dialPeer 拨号并建立双向流。
func (g *GrpcForwarder) dialPeer(nodeAddr string) (*grpcPeerStream, error) {
	conn, err := grpc.NewClient(nodeAddr, dialOptions()...)
	if err != nil {
		return nil, fmt.Errorf("new client %s: %w", nodeAddr, err)
	}
	conn.Connect() // 触发连接（懒连接 → 立即连接）

	client := pb.NewMessageForwardClient(conn)
	stream, err := client.ForwardStream(context.Background())
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("create stream to %s: %w", nodeAddr, err)
	}

	return &grpcPeerStream{
		nodeAddr: nodeAddr,
		conn:     conn,
		stream:   stream,
	}, nil
}

// readLoop 从双向流中读取 ack，保持流活跃。
func (g *GrpcForwarder) readLoop(peer *grpcPeerStream) {
	for {
		_, err := peer.stream.Recv()
		if err != nil {
			return
		}
	}
}

// SendAsync 通过 gRPC 双向流异步发送消息到目标节点。
// 如果目标节点尚未建立连接，自动触发 lazy connect（本次走 fallback）。
// 返回 true 表示消息已成功写入流（不保证已到达，投递语义由上层保证）。
func (g *GrpcForwarder) SendAsync(nodeAddr string, targetClientID int64, rawMsg []byte) bool {
	if g == nil || nodeAddr == "" || nodeAddr == g.selfAddr {
		return false
	}

	g.mu.RLock()
	peer, ok := g.streams[nodeAddr]
	g.mu.RUnlock()

	if !ok {
		g.connectToPeer(nodeAddr)
		return false
	}

	if peer.conn.GetState() == connectivity.Shutdown {
		g.mu.Lock()
		delete(g.streams, nodeAddr)
		g.mu.Unlock()
		peer.conn.Close()
		g.connectToPeer(nodeAddr)
		return false
	}

	peer.sendMu.Lock()
	err := peer.stream.Send(&pb.ForwardRequest{
		TargetClientId: targetClientID,
		RawMessage:     rawMsg,
	})
	peer.sendMu.Unlock()

	if err != nil {
		g.mu.Lock()
		delete(g.streams, nodeAddr)
		g.mu.Unlock()
		peer.conn.Close()
		g.connectToPeer(nodeAddr)
		return false
	}

	return true
}

// DiscoverAndConnect 通过 Redis 路由表发现所有在线节点并建立 gRPC 流。
func (g *GrpcForwarder) DiscoverAndConnect(ctx context.Context, routeTable *RouteTable) {
	if g == nil || routeTable == nil || routeTable.redis == nil {
		return
	}

	nodes, err := routeTable.redis.KeysCtx(ctx, "msg:nodes:*")
	if err != nil {
		logx.Errorw("gRPC discover nodes failed", logx.Field("err", err))
		return
	}

	for _, key := range nodes {
		nodeData, err := routeTable.redis.GetCtx(ctx, key)
		if err != nil || nodeData == "" {
			continue
		}

		var info NodeInfo
		if err := json.Unmarshal([]byte(nodeData), &info); err != nil {
			continue
		}

		if info.NodeAddr == g.selfAddr {
			continue
		}

		g.connectToPeer(info.NodeAddr)
	}

	logx.Infow("gRPC peer discovery completed",
		logx.Field("total_nodes", len(nodes)))
}

// Stop 关闭所有 gRPC 流和连接。
func (g *GrpcForwarder) Stop() {
	close(g.stopCh)

	g.mu.Lock()
	for nodeAddr, peer := range g.streams {
		peer.conn.Close()
		delete(g.streams, nodeAddr)
	}
	g.mu.Unlock()

	g.wg.Wait()
	logx.Infow("gRPC forwarder stopped")
}
