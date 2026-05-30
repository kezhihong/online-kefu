// Package ws 实现 WebSocket Hub — 消息路由、会话管理、排队分配。
// Hub 是核心枢纽，负责：
//   - 管理所有 WebSocket 客户端连接（访客 + 坐席）
//   - 管理所有会话生命周期（排队 → 进行中 → 已结束）
//   - 消息路由：在访客和坐席之间转发聊天消息
//   - 排队调度：维护访客排队队列和坐席在线队列
//   - 状态广播：排队更新、新会话通知、会话关闭等
//
// 目前为单机内存实现，后续可扩展至 Redis Pub/Sub + ZSET 排队。
package ws

import (
	"context"
	"github.com/goccy/go-json"
	"io"
	"math/rand"
	"message/internal/model"
	"message/internal/pkg/snowflake"
	"message/internal/types"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// ========================== 消息类型 & 结构体 ==========================

// WebSocket 消息类型常量，用于 type 字段区分不同业务消息。
const (
	MsgTypeHeartbeat       = "heartbeat"        // 心跳请求
	MsgTypeHeartbeatAck    = "heartbeat_ack"    // 心跳应答
	MsgTypeMessage         = "message"          // 聊天消息
	MsgTypeQueueUpdate     = "queue_update"     // 排队变化通知（坐席收到后调用 GET /admin/sessions 刷新）
	MsgTypeSessionClosed   = "session_closed"   // 会话关闭通知
	MsgTypeStatusChange    = "status_change"    // 坐席状态变更
	MsgTypeAcceptSession   = "accept_session"   // 坐席请求接入会话
	MsgTypeCloseSession    = "close_session"    // 坐席请求关闭会话
	MsgTypeAgentStatus     = "agent_status"     // 坐席状态广播
	MsgTypeVisitorOnline   = "visitor_online"   // 访客上线通知
	MsgTypeInitialState    = "initial_state"    // 坐席上线时推送初始状态
	MsgTypeSessionAccepted = "session_accepted" // 会话接入成功确认
)

// WSMessage WebSocket 消息信封，所有上行/下行消息均以此格式传输。
type WSMessage struct {
	Type string          `json:"type"`           // 消息类型，对应 MsgType* 常量
	Data json.RawMessage `json:"data,omitempty"` // 消息载荷，具体结构由 type 决定
}

// ChatMessage 聊天消息体，包含一条消息的完整信息。
type ChatMessage struct {
	MsgID     int64                  `json:"msg_id"`     // 消息 ID（雪花/时序生成）
	SessionID int64                  `json:"session_id"` // 所属会话 ID
	MsgType   int                    `json:"msg_type"`   // 消息类型：0=文本 1=图片 2=文件 …
	FromType  int                    `json:"from_type"`  // 发送方类型：1=访客 2=坐席
	FromID    string                 `json:"from_id"`    // 发送方 ID
	FromName  string                 `json:"from_name"`  // 发送方名称/昵称
	Content   map[string]interface{} `json:"content"`    // 消息内容（文本/图片/富媒体）
	SendTime  int64                  `json:"send_time"`  // 发送时间（Unix 秒）
	Status    int                    `json:"status"`     // 消息状态：1=发送中 2=已发送 3=已读
}

// sessionMeta 会话消息预览字段，原子更新避免与状态变更锁（accept/close）竞争。
// routeChatMessage 是热路径，每条消息都会更新 LastMessage/LastMessageTime，
// 使用 atomic.Value 无锁更新，避免与 acceptSession/closeSession 的 session.mu 互斥。
type sessionMeta struct {
	LastMessage     string // 最新一条消息文本，用于列表预览
	LastMessageTime int64  // 最新一条消息时间（Unix 秒）
}

// ========================== 客户端 ==========================

// ClientType 标识 WebSocket 客户端的角色类型。
type ClientType int

const (
	ClientVisitor ClientType = 1 // 访客端（H5/App）
	ClientAgent   ClientType = 2 // 坐席端（工作台）
)

// Client 表示一个 WebSocket 客户端连接，可以是访客或坐席。
// 每个 Client 可能关联多个会话（坐席同时处理多个会话，访客通常只有一个）。
type Client struct {
	ID         int64          // 客户端唯一 ID（访客=VisitorID，坐席=StaffID）
	Name       string         // 显示名称/昵称
	Avatar     string         // 头像 URL
	Type       ClientType     // 客户端类型：访客 / 坐席
	Conn       WSConn         // 底层 WebSocket 连接抽象
	Send       chan []byte    // 发送队列，WritePump 从此读取并写入 Conn
	Hub        *Hub           // 所属 Hub 实例
	SessionIDs map[int64]bool // 关联的会话 ID 集合（坐席可能关联多个）

	mu sync.Mutex // 保护 Send channel 等并发字段
}

// SendMessage 将数据写入 Client 的发送队列。
// 如果队列已满（说明客户端消费过慢），则触发 Unregister 主动断开连接。
func (c *Client) SendMessage(data []byte) {
	select {
	case c.Send <- data:
	default:
		c.Hub.Unregister <- c
	}
}

// ========================== Client Pump ==========================

func (c *Client) readPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if err != io.EOF {
				logx.Errorw("WS read error", logx.Field("err", err))
			}
			break
		}
		c.Hub.HandleMessage(c, message)
	}
}

func (c *Client) writePump() {
	defer c.Conn.Close()

	for message := range c.Send {
		if err := c.Conn.WriteMessage(1, message); err != nil { // 1 = TextMessage
			logx.Errorw("WS write error", logx.Field("err", err))
			return
		}
	}
}

// ========================== 会话 ==========================

// Session 表示一个客服会话，记录访客与坐席之间的对话状态。
// 生命周期：排队(0) → 进行中(1) → 已结束(2)。
// 当前为内存存储，后续将持久化到 DB 并由 message-service 管理。
type Session struct {
	SessionID     int64  // 会话 ID
	VisitorID     int64  // 访客 ID
	VisitorName   string // 访客昵称
	VisitorAvatar string // 访客头像 URL
	StaffID       int64  // 分配的坐席 ID（0=未分配/排队中）
	Status        int    // 会话状态：0=排队中, 1=进行中, 2=已结束
	Channel       int    // 接入渠道
	CreatedAt     int64  // 创建时间（Unix 秒）
	QueuePosition int    // 排队位置（1-based），仅在 Status=0 时有意义
	Version       int64  // 版本号（全局 SessionVersion 快照），用于 VT 增量同步

	meta atomic.Value // *sessionMeta — 热路径消息预览字段，原子更新无锁竞争
	mu   sync.Mutex   // 保护 Session 状态字段（Status/StaffID/QueuePosition）的并发读写
}

// loadMeta 无锁读取会话消息预览字段。
// 若从未设置返回空 sessionMeta，调用方无需 nil 检查。
func (s *Session) loadMeta() *sessionMeta {
	if v := s.meta.Load(); v != nil {
		return v.(*sessionMeta)
	}
	return &sessionMeta{}
}

// storeMeta 无锁更新会话消息预览字段。
func (s *Session) storeMeta(msg string, ts int64) {
	s.meta.Store(&sessionMeta{LastMessage: msg, LastMessageTime: ts})
}

// ToInfo 将 Session 转换为 types.SessionInfo，用于序列化响应。
// 方法内部加锁保证并发安全。
func (s *Session) ToInfo() types.SessionInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	meta := s.loadMeta()
	return types.SessionInfo{
		SessionID:       s.SessionID,
		VisitorID:       s.VisitorID,
		VisitorName:     s.VisitorName,
		VisitorAvatar:   s.VisitorAvatar,
		StaffID:         s.StaffID,
		Status:          s.Status,
		Channel:         s.Channel,
		QueuePosition:   s.QueuePosition,
		LastMessage:     meta.LastMessage,
		LastMessageTime: meta.LastMessageTime,
	}
}

// ========================== Hub ==========================

// Hub 是 WebSocket 系统的核心枢纽，负责管理所有客户端连接和会话状态。
// 采用 Channel 模式实现无锁事件循环：所有写操作通过 Register/Unregister
// channel 串行化到 Run() goroutine 中处理，读操作通过 RLock/RUnlock 实现并发安全。
//
// 扩展方向：
//   - AgentQueue 可从 []int64 替换为 ZSET（按负载/空闲时间排序，实现智能分配）
//   - VisitorQueue 可从 []int64 替换为 ZSET（按优先级/等待时间排序）
//   - 多实例部署时，需将 Hub 状态迁移到 Redis Pub/Sub + ZSET
type Hub struct {
	Clients        map[int64]*Client  // clientID → Client，所有在线连接
	Sessions       map[int64]*Session // sessionID → Session，所有会话（含已结束）
	Register       chan *Client       // 注册 channel，Run() 中串行消费
	Unregister     chan *Client       // 注销 channel，Run() 中串行消费
	Broadcast      chan []byte        // 全局广播 channel（预留，当前未使用）
	AgentQueue     []int64            // 在线坐席 clientID 列表（待扩展为 ZSET 实现智能分配）
	VisitorQueue   []int64            // 排队中的 sessionID 列表，FIFO 顺序
	NextSessionID  int64              // 自增会话 ID 种子（微秒时间戳 + 随机数）
	SessionVersion int64              // 全局会话版本号，任何会话变更时 +1，用于 VT 增量同步

	// DB 持久化模型（由 main.go 在 ServiceContext 初始化后注入）
	// 为 nil 时不执行 DB 写入，仅维护内存状态
	SessionModel model.KfSessionModel
	MessageModel model.KfMessageModel
	VisitorModel model.KfVisitorModel

	// 多节点支持（nil 表示单节点模式，向后兼容）
	NodeID        string         // 当前节点唯一标识，如 "msg-node-1"
	NodeAddr      string         // 当前节点内部通信地址 host:port，如 "msg-node-1:8882"
	RouteTable    *RouteTable    // Redis 用户路由表，nil 表示单节点模式
	Forwarder     *Forwarder     // HTTP 批量转发客户端（gRPC fallback）
	GrpcForwarder *GrpcForwarder // gRPC 流式转发客户端（优先使用）

	// DB 异步写入池（固定 worker 复用 goroutine，替代每条消息 go func()）
	dbWriteCh chan *model.KfMessage // 缓冲 1024，满时降级同步写入
	dbStopCh  chan struct{}         // 关闭信号

	Mu sync.RWMutex // 读写锁：写操作在 Run() 内串行，读操作通过 RLock 并发安全
}

// Lock/Unlock/RLock/RUnlock 导出供跨包访问（如 visitor handler 需要临时持有写锁）。
func (h *Hub) Lock()    { h.Mu.Lock() }
func (h *Hub) Unlock()  { h.Mu.Unlock() }
func (h *Hub) RLock()   { h.Mu.RLock() }
func (h *Hub) RUnlock() { h.Mu.RUnlock() }

// DefaultHub 是全局唯一的 Hub 实例，在 init() 中创建并启动。
var DefaultHub *Hub

// NewHub 创建一个新的 Hub 实例，初始化所有 map 和 channel。
// NextSessionID 使用当前微秒时间戳 + 随机数作为种子，保证全局唯一。
func NewHub() *Hub {
	return &Hub{
		Clients:        make(map[int64]*Client),
		Sessions:       make(map[int64]*Session),
		Register:       make(chan *Client, 256),
		Unregister:     make(chan *Client, 256),
		Broadcast:      make(chan []byte, 1024),
		AgentQueue:     make([]int64, 0),
		VisitorQueue:   make([]int64, 0),
		NextSessionID:  time.Now().UnixNano()/1000 + int64(rand.Intn(10000)),
		SessionVersion: 0,
		dbWriteCh:      make(chan *model.KfMessage, 1024),
		dbStopCh:       make(chan struct{}),
	}
}

// StartDBWriter 启动固定数量的 DB 写入 worker，复用 goroutine 避免每条消息分配新 goroutine。
// 应在 Hub 初始化且 MessageModel 注入后调用。
func (h *Hub) StartDBWriter() {
	const numWorkers = 4
	for i := 0; i < numWorkers; i++ {
		go h.dbWorker()
	}
	logx.Infow("DB writer pool started", logx.Field("workers", numWorkers))
}

// StopDBWriter 关闭 DB 写入池，等待所有 worker 退出。
func (h *Hub) StopDBWriter() {
	close(h.dbStopCh)
}

// dbWriter 从 dbWriteCh 读取消息并批量写入数据库。
// 通过 dbStopCh 信号优雅退出。
func (h *Hub) dbWorker() {
	for {
		select {
		case msg := <-h.dbWriteCh:
			if msg == nil {
				continue
			}
			if _, err := h.MessageModel.Insert(context.Background(), msg); err != nil {
				logx.Errorw("DB write failed",
					logx.Field("msg_id", msg.MsgId),
					logx.Field("err", err))
			}
		case <-h.dbStopCh:
			return
		}
	}
}

// incrSessionVersion 递增全局会话版本号并返回新值。
// 必须在 h.Mu.Lock() 保护区内调用。
func (h *Hub) incrSessionVersion() int64 {
	h.SessionVersion++
	return h.SessionVersion
}

// LoadFromDB 从数据库恢复所有未关闭会话，重建内存状态。
// 必须在 SessionModel 注入后、Run() 启动前调用。
// 若 SessionModel 为 nil 则跳过，纯内存模式运行。
func (h *Hub) LoadFromDB(ctx context.Context) error {
	if h.SessionModel == nil {
		return nil
	}

	rows, err := h.SessionModel.FindOpenSessions(ctx)
	if err != nil {
		return err
	}

	h.Mu.Lock()
	defer h.Mu.Unlock()

	// 重建 VisitorQueue（排队中，status=0，按 created_at 升序）
	h.VisitorQueue = make([]int64, 0, len(rows))
	for _, row := range rows {
		s := &Session{
			SessionID:     int64(row.SessionId),
			VisitorID:     int64(row.VisitorId),
			VisitorName:   "",
			VisitorAvatar: "",
			StaffID:       int64(row.StaffId),
			Status:        int(row.Status),
			Channel:       int(row.Channel),
			CreatedAt:     int64(row.CreatedAt),
			QueuePosition: int(row.QueuePosition),
		}
		h.Sessions[s.SessionID] = s
		if row.Status == 0 {
			h.VisitorQueue = append(h.VisitorQueue, s.SessionID)
		}
	}

	// 恢复 NextSessionID，确保新 ID 大于所有已有 ID
	maxID, err := h.SessionModel.MaxSessionID(ctx)
	if err == nil && int64(maxID) >= h.NextSessionID {
		h.NextSessionID = int64(maxID) + 1
	}

	logx.Infow("Hub state loaded from DB",
		logx.Field("total_sessions", len(h.Sessions)),
		logx.Field("queued", len(h.VisitorQueue)),
		logx.Field("active", len(h.Sessions)-len(h.VisitorQueue)),
		logx.Field("next_session_id", h.NextSessionID))

	return nil
}

// Run 启动 Hub 的主事件循环，必须在独立 goroutine 中调用（go hub.Run()）。
// 监听 Register / Unregister channel，串行处理客户端上下线：
//
//   - Register：将 Client 加入 Clients map；若为坐席则加入 AgentQueue，
//     并推送当前排队列表和该坐席的活跃会话（InitialState）。
//   - Unregister：将 Client 从 Clients map 移除，关闭 Send channel，
//     从 AgentQueue 剔除；将该坐席进行中的会话全部退回排队状态，
//     递增版本号，并通知所有坐席更新排队列表。
//
// 重要：向 Client 发送消息在锁外执行（SendToClient 内部使用 RLock），
// 避免在持有写锁时因 Send channel 满而阻塞导致死锁。
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Mu.Lock()
			h.Clients[client.ID] = client
			logx.Infow("WS client registered",
				logx.Field("client_id", client.ID),
				logx.Field("type", client.Type),
				logx.Field("name", client.Name))
			if client.Type == ClientAgent {
				h.AgentQueue = append(h.AgentQueue, client.ID)
				h.Mu.Unlock()
				// 通知新坐席通过 HTTP sessions 接口加载数据（不内联 queue/active）
				h.SendToClient(client.ID, MsgTypeInitialState, map[string]interface{}{
					"action": "refresh",
				})
			} else {
				h.Mu.Unlock()
			}
			// 多节点：注册到 Redis 路由表，使其他节点可以发现此用户
			if h.RouteTable != nil {
				_ = h.RouteTable.Register(context.Background(), client.ID)
			}

		case client := <-h.Unregister:
			h.Mu.Lock()
			if _, ok := h.Clients[client.ID]; ok {
				logx.Infow("WS client unregistered",
					logx.Field("client_id", client.ID),
					logx.Field("type", client.Type))
				delete(h.Clients, client.ID)
				close(client.Send)

				// 清理 agent queue
				for i, aid := range h.AgentQueue {
					if aid == client.ID {
						h.AgentQueue = append(h.AgentQueue[:i], h.AgentQueue[i+1:]...)
						break
					}
				}
				// 释放该坐席的会话（通过 client.SessionIDs 快速定位，避免遍历全部会话）
				needNotify := false
				for sid := range client.SessionIDs {
					if s, ok := h.Sessions[sid]; ok && s.Status == 1 {
						s.Status = 0
						s.StaffID = 0
						s.Version = h.incrSessionVersion()
						h.VisitorQueue = append(h.VisitorQueue, sid)
						needNotify = true
					}
				}
				h.Mu.Unlock()
				if needNotify {
					h.NotifyAgentsRefresh()
				}
				// 多节点：从 Redis 路由表移除（锁外操作，避免阻塞事件循环）
				if h.RouteTable != nil {
					_ = h.RouteTable.Unregister(context.Background(), client.ID)
				}
			} else {
				h.Mu.Unlock()
			}
		}
	}
}

// ========================== 消息路由 ==========================

// HandleMessage 是 WebSocket 消息的总入口，根据 msg.Type 分发到对应处理器。
// 由每个 Client 的 ReadPump goroutine 调用。
//
// 支持的消息类型：
//   - heartbeat → 回复 heartbeat_ack
//   - status_change → 坐席状态变更（忙碌/离线等）
//   - message → 聊天消息，路由到 routeChatMessage
//   - accept_session → 坐席接入会话
//   - close_session → 坐席关闭会话
//   - visitor_register → H5 访客注册，自动创建排队会话
func (h *Hub) HandleMessage(client *Client, raw []byte) {
	var msg WSMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		logx.Errorw("WS invalid message", logx.Field("err", err))
		return
	}

	switch msg.Type {
	case MsgTypeHeartbeat:
		h.SendRawToClient(client.ID, heartbeatAckBytes)
		// 多节点：续期路由表 TTL，确保其他节点可持续发现此用户
		if h.RouteTable != nil {
			_ = h.RouteTable.Refresh(context.Background(), client.ID)
		}

	case MsgTypeStatusChange:
		var data struct {
			Status int `json:"status"`
		}
		json.Unmarshal(msg.Data, &data)
		logx.Infow("Agent status change",
			logx.Field("agent_id", client.ID),
			logx.Field("status", data.Status))

	case MsgTypeMessage:
		var chat ChatMessage
		if err := json.Unmarshal(msg.Data, &chat); err != nil {
			logx.Errorw("WS invalid chat message", logx.Field("err", err))
			return
		}
		h.routeChatMessage(client, &chat)

	case MsgTypeAcceptSession:
		var data struct {
			SessionID int64 `json:"session_id"`
		}
		json.Unmarshal(msg.Data, &data)
		h.acceptSession(client.ID, data.SessionID)

	case MsgTypeCloseSession:
		var data struct {
			SessionID int64 `json:"session_id"`
		}
		json.Unmarshal(msg.Data, &data)
		h.closeSession(client.ID, data.SessionID)

	case "visitor_register":
		// H5 访客注册
		var data struct {
			Nickname string `json:"nickname"`
		}
		json.Unmarshal(msg.Data, &data)
		h.registerVisitor(client, data.Nickname)

	default:
		logx.Infow("WS unknown message type", logx.Field("type", msg.Type))
	}
}

// routeChatMessage 路由聊天消息到正确的接收方。
//
// 路由规则：
//   - 访客发消息 → 推送给该会话的坐席；若无坐席（排队中），广播给所有在线坐席
//   - 坐席发消息 → 推送给对应会话的访客
//
// 同时更新会话的最新消息预览（用于列表展示），并回显消息给发送方。
func (h *Hub) routeChatMessage(client *Client, chat *ChatMessage) {
	h.Mu.RLock()
	session, ok := h.Sessions[chat.SessionID]
	h.Mu.RUnlock()
	if !ok {
		return
	}

	chat.SendTime = time.Now().Unix()
	chat.Status = 2 // 已发送

	// 若前端未提供 msg_id，使用 Snowflake 生成
	if chat.MsgID == 0 {
		chat.MsgID = GenerateMsgID()
	}

	// 提取消息文本用于会话预览
	msgText := "[消息]"
	if chat.Content != nil {
		if text, ok := chat.Content["text"].(string); ok && text != "" {
			msgText = text
		}
	}

	// 更新会话最新消息（原子操作，避免与 acceptSession/closeSession 的 mu 互斥）
	session.storeMeta(msgText, chat.SendTime)

	// 持久化：消息写入 DB（通过 worker 池异步写入，避免每条消息分配 goroutine）
	if h.MessageModel != nil && h.dbWriteCh != nil {
		contentJSON, _ := json.Marshal(chat.Content)
		select {
		case h.dbWriteCh <- &model.KfMessage{
			MsgId:     uint64(chat.MsgID),
			SessionId: uint64(chat.SessionID),
			Type:      uint64(chat.MsgType),
			FromType:  uint64(chat.FromType),
			FromId:    chat.FromID,
			Content:   string(contentJSON),
			Status:    2,
			SendTime:  uint64(chat.SendTime),
			CreatedAt: uint64(time.Now().Unix()),
		}:
		default:
			// 队列满则降级同步写入，防止消息丢失
			go func() {
				_, _ = h.MessageModel.Insert(context.Background(), &model.KfMessage{
					MsgId:     uint64(chat.MsgID),
					SessionId: uint64(chat.SessionID),
					Type:      uint64(chat.MsgType),
					FromType:  uint64(chat.FromType),
					FromId:    chat.FromID,
					Content:   string(contentJSON),
					Status:    2,
					SendTime:  uint64(chat.SendTime),
					CreatedAt: uint64(time.Now().Unix()),
				})
			}()
		}
	}

	raw, _ := json.Marshal(WSMessage{
		Type: MsgTypeMessage,
		Data: mustMarshal(chat),
	})

	if client.Type == ClientVisitor {
		// 访客 → 推送给坐席
		session.mu.Lock()
		staffID := session.StaffID
		session.mu.Unlock()
		if staffID > 0 {
			h.sendOrForward(staffID, raw)
		} else {
			// 排队中的会话：广播给所有在线坐席（使用原始字节，避免 N 次重复编码）
			h.broadcastToAgentsRaw(raw)
		}
		// 同时回显给访客
		h.SendRawToClient(client.ID, raw)
	} else {
		// 坐席 → 推送给访客
		session.mu.Lock()
		visitorID := session.VisitorID
		session.mu.Unlock()
		h.sendOrForward(visitorID, raw)
		// 同时回显给坐席
		h.SendRawToClient(client.ID, raw)
	}
}

// registerVisitor 处理访客注册：设置昵称、创建会话并加入排队队列。
//
// 流程：
//  1. 更新 Client 的 Name 和 Type
//  2. 创建 Session（Status=0 排队中）并加入 VisitorQueue
//  3. 通知访客：session_created（含会话 ID 和排队位置）
//  4. 若排队队列之前为空（新访客立即有坐席可用场景），通知所有坐席有新会话
//  5. 广播排队更新
func (h *Hub) registerVisitor(client *Client, nickname string) {
	client.Name = nickname
	client.Type = ClientVisitor

	// 创建会话
	sessionID := h.NextSessionID
	h.NextSessionID++

	session := &Session{
		SessionID:     sessionID,
		VisitorID:     client.ID,
		VisitorName:   nickname,
		VisitorAvatar: "",
		Status:        0, // 排队中
		Channel:       0,
		CreatedAt:     time.Now().Unix(),
	}

	h.Mu.Lock()
	h.Sessions[sessionID] = session
	client.SessionIDs[sessionID] = true
	session.Version = h.incrSessionVersion()
	queueLen := len(h.VisitorQueue)
	h.VisitorQueue = append(h.VisitorQueue, sessionID)
	pos := len(h.VisitorQueue)
	now := uint64(time.Now().Unix())
	h.Mu.Unlock()

	// 持久化：将访客写入 DB（同步，确保 NotifyAgentsRefresh → fetchSessions 能读到新数据）
	if h.VisitorModel != nil {
		_, _ = h.VisitorModel.Insert(context.Background(), &model.KfVisitor{
			VisitorId:         uint64(client.ID),
			Nickname:          nickname,
			LastVisitTime:     now,
			TotalSessionCount: 1,
			CreatedAt:         now,
			UpdatedAt:         now,
		})
	}
	// 持久化：将会话写入 DB（同步，确保 NotifyAgentsRefresh → fetchSessions 能读到新数据）
	if h.SessionModel != nil {
		_, _ = h.SessionModel.Insert(context.Background(), &model.KfSession{
			SessionId:     uint64(sessionID),
			VisitorId:     uint64(client.ID),
			StaffId:       0,
			Status:        0,
			Channel:       0,
			Source:        0,
			QueuePosition: uint64(pos),
			CreatedAt:     now,
			UpdatedAt:     now,
		})
	}

	// 通知访客
	h.SendToClient(client.ID, "session_created", map[string]interface{}{
		"session_id":     sessionID,
		"status":         0,
		"queue_position": pos,
	})

	// 通知所有在线坐席
	if queueLen == 0 {
		h.notifyAgentsNewSession(session)
	}
	h.NotifyAgentsRefresh()
}

// acceptSession 坐席接入会话：将排队中的会话分配给自己。
//
// 流程：
//  1. 设置 Session.Status=1（进行中）、Session.StaffID=agentID
//  2. 从 VisitorQueue 移除该会话
//  3. 关联坐席 Client 到会话
//  4. 通知坐席：session_accepted（含完整会话信息）
//  5. 通知访客：会话被接起（含坐席名称）
//  6. 递增版本号
//  7. 广播排队更新
func (h *Hub) acceptSession(agentID int64, sessionID int64) {
	h.Mu.Lock()
	session, ok := h.Sessions[sessionID]
	if !ok {
		h.Mu.Unlock()
		return
	}
	session.mu.Lock()
	session.Status = 1
	session.StaffID = agentID
	session.QueuePosition = 0
	session.mu.Unlock()

	// 从排队队列移除
	for i, sid := range h.VisitorQueue {
		if sid == sessionID {
			h.VisitorQueue = append(h.VisitorQueue[:i], h.VisitorQueue[i+1:]...)
			break
		}
	}

	// 关联坐席到会话
	if agent, ok := h.Clients[agentID]; ok {
		agent.SessionIDs[sessionID] = true
	}
	session.Version = h.incrSessionVersion()
	visitorID := session.VisitorID
	h.Mu.Unlock()
	info := session.ToInfo()
	// 持久化：更新 DB 中会话状态为进行中（同步，确保 NotifyAgentsRefresh → fetchSessions 能读到最新状态）
	if h.SessionModel != nil {
		_ = h.SessionModel.UpdateStatus(context.Background(),
			uint64(sessionID), 1, uint64(agentID))
	}

	// 通知接受坐席：会话已接入（携带完整会话信息）
	h.SendToClient(agentID, MsgTypeSessionAccepted, info)
	// 通知访客：会话已被接起
	h.SendToClient(visitorID, "session_accepted", map[string]interface{}{
		"session_id": sessionID,
		"agent_name": h.getClientName(agentID),
	})
	// 广播排队更新给所有坐席
	h.NotifyAgentsRefresh()
}

// closeSession 坐席关闭会话：将会话标记为已结束，通知双方。
//
// 流程：
//  1. 设置 Session.Status=2（已结束）
//  2. 递增版本号，清理 SessionIDs
//  3. 通知访客和坐席：session_closed
//  4. 广播排队更新（若有排队中的会话，列表需要刷新）
func (h *Hub) closeSession(agentID int64, sessionID int64) {
	h.Mu.Lock()
	session, ok := h.Sessions[sessionID]
	if !ok {
		h.Mu.Unlock()
		return
	}
	session.mu.Lock()
	session.Status = 2
	session.mu.Unlock()
	session.Version = h.incrSessionVersion()
	visitorID := session.VisitorID
	// 清理 SessionIDs，防止长期运行内存泄漏
	if agent, ok := h.Clients[agentID]; ok {
		delete(agent.SessionIDs, sessionID)
	}
	if visitor, ok := h.Clients[visitorID]; ok {
		delete(visitor.SessionIDs, sessionID)
	}
	h.Mu.Unlock()

	// 持久化：更新 DB 中会话状态为已结束（同步，确保 NotifyAgentsRefresh → fetchSessions 能读到最新状态）
	if h.SessionModel != nil {
		_ = h.SessionModel.UpdateStatus(context.Background(),
			uint64(sessionID), 2, uint64(agentID))
	}

	// 通知双方
	h.SendToClient(visitorID, MsgTypeSessionClosed, map[string]interface{}{
		"session_id": sessionID,
	})
	h.SendToClient(agentID, MsgTypeSessionClosed, map[string]interface{}{
		"session_id": sessionID,
	})
	// 广播排队更新（如果有排队的话）
	h.NotifyAgentsRefresh()
}

// notifyAgentsNewSession 向所有在线坐席推送新会话通知。
// 当有新访客进入排队时调用，让坐席看到新的待处理会话。
func (h *Hub) notifyAgentsNewSession(session *Session) {
	info := session.ToInfo()
	for _, aid := range h.AgentQueue {
		h.SendToClient(aid, MsgTypeQueueUpdate, info)
	}
}

// broadcastToAgents 向所有在线坐席广播消息（快照 AgentQueue 后锁外发送）。
// 用于排队中的访客消息群发等场景，确保所有坐席都能看到最新动态。
func (h *Hub) broadcastToAgents(msgType string, data interface{}) {
	h.Mu.RLock()
	agents := make([]int64, len(h.AgentQueue))
	copy(agents, h.AgentQueue)
	h.Mu.RUnlock()
	for _, aid := range agents {
		h.SendToClient(aid, msgType, data)
	}
}

// broadcastToAgentsRaw 向所有在线坐席广播已序列化的原始字节。
// 相比 broadcastToAgents，避免了循环内 N 次 json.Marshal 重复编码。
// 由 routeChatMessage 调用（该函数已提前完成序列化）。
func (h *Hub) broadcastToAgentsRaw(raw []byte) {
	h.Mu.RLock()
	agents := make([]int64, len(h.AgentQueue))
	copy(agents, h.AgentQueue)
	h.Mu.RUnlock()
	for _, aid := range agents {
		h.SendRawToClient(aid, raw)
	}
}

// NotifyAgentsRefresh 通知所有在线坐席排队状态已变化，坐席端收到 queue_update 后应调用 GET /admin/sessions 刷新列表。
// 调用时机：新访客入队、坐席接入/关闭会话、坐席下线释放会话。
// 携带当前全局版本号，前端可用 ?since= 实现增量同步。
func (h *Hub) NotifyAgentsRefresh() {
	h.Mu.RLock()
	agents := make([]int64, len(h.AgentQueue))
	copy(agents, h.AgentQueue)
	version := h.SessionVersion
	h.Mu.RUnlock()
	for _, aid := range agents {
		h.SendToClient(aid, MsgTypeQueueUpdate, map[string]interface{}{
			"action":  "refresh",
			"version": version,
		})
	}
}

// ========================== 工具方法 ==========================

// SendToClient 构建 WSMessage 信封并发送给指定客户端。
// msgType 对应 MsgType* 常量，data 会序列化为 JSON。
// 如果 clientID 不在线，消息静默丢弃。
func (h *Hub) SendToClient(clientID int64, msgType string, data interface{}) {
	raw, _ := json.Marshal(WSMessage{
		Type: msgType,
		Data: mustMarshal(data),
	})
	h.SendRawToClient(clientID, raw)
}

// SendRawToClient 将原始字节直接发送给指定客户端，跳过信封封装。
// 用于消息回显等场景（发送方已持有完整 WSMessage 的 JSON）。
func (h *Hub) SendRawToClient(clientID int64, data []byte) {
	h.Mu.RLock()
	client, ok := h.Clients[clientID]
	h.Mu.RUnlock()
	if ok {
		client.SendMessage(data)
	}
}

// isLocalClient 判断指定 clientID 是否连接在当前节点。
// 用于消息路由时决定本地直推还是跨节点转发。
func (h *Hub) isLocalClient(clientID int64) bool {
	h.Mu.RLock()
	defer h.Mu.RUnlock()
	_, ok := h.Clients[clientID]
	return ok
}

// sendOrForward 发送已序列化的消息到目标客户端：本地则直推，否则通过路由表跨节点转发。
// rawMsg 是已序列化的完整 WSMessage JSON（避免重复编码）。
func (h *Hub) sendOrForward(targetID int64, rawMsg []byte) {
	if h.isLocalClient(targetID) {
		// 目标在本节点 → 本地内存直推（<1ms）
		h.SendRawToClient(targetID, rawMsg)
		return
	}

	// 目标不在本节点 → 通过 Redis 路由表 + HTTP 转发
	if h.RouteTable != nil && h.Forwarder != nil {
		ctx := context.Background()
		nodeAddr, err := h.RouteTable.Resolve(ctx, targetID)
		if err != nil {
			logx.Errorw("sendOrForward: resolve failed",
				logx.Field("target_id", targetID),
				logx.Field("err", err))
			return
		}
		if nodeAddr == "" {
			// 路由表中无此用户，可能已离线，静默丢弃
			logx.Debugw("sendOrForward: target not online",
				logx.Field("target_id", targetID))
			return
		}
		if nodeAddr == h.NodeAddr {
			// 路由表显示在本节点但本地 Clients 中不存在（极端情况：刚断开）
			// 此时 SendRawToClient 会静默丢弃，这里直接尝试本地投递一次
			h.SendRawToClient(targetID, rawMsg)
			return
		}

		// 跨节点转发 → gRPC 双向流优先，HTTP 批量兜底
		// 优先尝试 gRPC（持久流，零连接开销）
		if h.GrpcForwarder != nil && h.GrpcForwarder.SendAsync(nodeAddr, targetID, rawMsg) {
			return
		}
		// gRPC 不可用（首次连接、流断开中等）→ fallback HTTP 批量转发
		if h.Forwarder != nil {
			h.Forwarder.ForwardAsync(nodeAddr, targetID, rawMsg)
		}
		return
	}

	// 无路由表（单节点模式）→ 本地投递
	h.SendRawToClient(targetID, rawMsg)
}

// getClientName 根据 clientID 查找客户端名称（读锁保护）。
func (h *Hub) getClientName(clientID int64) string {
	h.Mu.RLock()
	defer h.Mu.RUnlock()
	if c, ok := h.Clients[clientID]; ok {
		return c.Name
	}
	return ""
}

// mustMarshal 将任意值序列化为 json.RawMessage。nil 值返回 {}。
// JSON 序列化错误被忽略（data 由内部构建，可保证合法）。
func mustMarshal(v interface{}) json.RawMessage {
	if v == nil {
		return json.RawMessage("{}")
	}
	data, _ := json.Marshal(v)
	return data
}

// init 初始化全局 Hub、预计算心跳回包、启动事件循环。
func init() {
	heartbeatAckBytes, _ = json.Marshal(WSMessage{
		Type: MsgTypeHeartbeatAck,
		Data: json.RawMessage("{}"),
	})

	DefaultHub = NewHub()
	go DefaultHub.Run()
}

// WSConn 抽象 WebSocket 连接接口，便于单元测试时 mock。
// 当前使用 gobwas/ws，实现零拷贝高性能 WebSocket 通信。
type WSConn interface {
	ReadMessage() (messageType int, p []byte, err error)
	WriteMessage(messageType int, data []byte) error
	Close() error
}

// NewSessionID 生成全局唯一会话 ID（微秒时间戳 + 随机后缀）。
func NewSessionID() int64 {
	return time.Now().UnixNano()/1000 + int64(rand.Intn(10000))
}

// heartbeatAckBytes 预序列化的心跳应答消息，避免每次心跳都 json.Marshal。
// 每个客户端每 15 秒一次心跳，1000 连接 = ~66 次/秒，预计算可省去大量 CPU。
var heartbeatAckBytes []byte

// msgIDGen 全局 Snowflake 消息 ID 生成器。
var msgIDGen = snowflake.NewGenerator(1)

// GenerateMsgID 使用 Snowflake 算法生成全局唯一消息 ID（int64）。
func GenerateMsgID() int64 {
	return msgIDGen.Next()
}
