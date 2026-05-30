// Package ws gRPC 会话服务实现。
//
// 提供管理端会话列表、消息历史、接起会话等 RPC，
// 供 gateway、admin-service 等上游服务通过 gRPC 调用。
package ws

import (
	"context"

	"message/internal/ws/pb"

	"github.com/goccy/go-json"
	"github.com/zeromicro/go-zero/core/logx"
)

// ========================== SessionService gRPC 实现 ==========================

// GrpcSessionServer 实现 pb.SessionServiceServer 接口。
// 直接操作 Hub 内存状态和 DB Model，与现有 REST handler 共享同一逻辑。
type GrpcSessionServer struct {
	pb.UnimplementedSessionServiceServer
	hub *Hub
}

// NewGrpcSessionServer 创建会话 gRPC 服务端。
func NewGrpcSessionServer(hub *Hub) *GrpcSessionServer {
	return &GrpcSessionServer{hub: hub}
}

// ListSessions 查询会话列表（全量 DB 或 VT 增量 Hub 内存）。
func (s *GrpcSessionServer) ListSessions(ctx context.Context, req *pb.ListSessionsRequest) (*pb.ListSessionsResponse, error) {
	since := req.Since

	if since > 0 {
		return s.listIncremental(since), nil
	}
	return s.listFull(ctx), nil
}

// listFull 从 DB 全量加载未关闭会话。
func (s *GrpcSessionServer) listFull(ctx context.Context) *pb.ListSessionsResponse {
	if s.hub.SessionModel == nil || s.hub.VisitorModel == nil || s.hub.MessageModel == nil {
		return &pb.ListSessionsResponse{Code: 60005, Msg: "服务未初始化"}
	}

	sessions, err := s.hub.SessionModel.FindOpenSessions(ctx)
	if err != nil {
		logx.Errorw("gRPC ListSessions: DB query failed", logx.Field("err", err))
		return &pb.ListSessionsResponse{Code: 60005, Msg: "查询失败"}
	}

	// 批量查询访客信息
	visitorIDs := make([]uint64, 0)
	visitorIDSet := make(map[uint64]bool)
	sessionIDs := make([]uint64, 0, len(sessions))
	for _, row := range sessions {
		sessionIDs = append(sessionIDs, row.SessionId)
		if row.VisitorId > 0 && !visitorIDSet[row.VisitorId] {
			visitorIDs = append(visitorIDs, row.VisitorId)
			visitorIDSet[row.VisitorId] = true
		}
	}

	visitorMap, _ := s.hub.VisitorModel.FindByIds(ctx, visitorIDs)
	latestMsgMap, _ := s.hub.MessageModel.FindLatestBySessionIds(ctx, sessionIDs)

	// Hub 排队位置
	s.hub.RLock()
	queuePosMap := make(map[int64]int32, len(s.hub.VisitorQueue))
	for i, sid := range s.hub.VisitorQueue {
		queuePosMap[sid] = int32(i + 1)
	}
	s.hub.RUnlock()

	queueList := make([]*pb.SessionInfo, 0)
	activeList := make([]*pb.SessionInfo, 0)

	for _, row := range sessions {
		info := &pb.SessionInfo{
			SessionId: int64(row.SessionId),
			VisitorId: int64(row.VisitorId),
			StaffId:   int64(row.StaffId),
			Status:    int32(row.Status),
			Channel:   int32(row.Channel),
		}

		if v, ok := visitorMap[row.VisitorId]; ok {
			info.VisitorName = v.Nickname
			info.VisitorAvatar = v.Avatar
		}
		if msg, ok := latestMsgMap[row.SessionId]; ok {
			info.LastMessage = extractText(msg.Content, 50)
			info.LastMessageTime = int64(msg.SendTime)
		} else {
			info.LastMessageTime = int64(row.CreatedAt)
		}
		if row.Status == 0 {
			if pos, ok := queuePosMap[int64(row.SessionId)]; ok {
				info.QueuePosition = pos
			}
		}

		switch row.Status {
		case 0:
			queueList = append(queueList, info)
		case 1:
			activeList = append(activeList, info)
		}
	}

	return &pb.ListSessionsResponse{
		Code:    0,
		Msg:     "ok",
		Queue:   queueList,
		Active:  activeList,
		Version: s.hub.SessionVersion,
	}
}

// listIncremental 从 Hub 内存 VT 增量返回 Version > since 的会话。
func (s *GrpcSessionServer) listIncremental(since int64) *pb.ListSessionsResponse {
	s.hub.RLock()
	defer s.hub.RUnlock()

	queueList := make([]*pb.SessionInfo, 0)
	activeList := make([]*pb.SessionInfo, 0)

	for _, sess := range s.hub.Sessions {
		if sess.Version <= since {
			continue
		}
		meta := sess.loadMeta()
		info := &pb.SessionInfo{
			SessionId:       sess.SessionID,
			VisitorId:       sess.VisitorID,
			VisitorName:     sess.VisitorName,
			VisitorAvatar:   sess.VisitorAvatar,
			StaffId:         sess.StaffID,
			Status:          int32(sess.Status),
			Channel:         int32(sess.Channel),
			QueuePosition:   int32(sess.QueuePosition),
			LastMessage:     meta.LastMessage,
			LastMessageTime: meta.LastMessageTime,
		}
		switch sess.Status {
		case 0:
			queueList = append(queueList, info)
		case 1:
			activeList = append(activeList, info)
		}
	}

	return &pb.ListSessionsResponse{
		Code:    0,
		Msg:     "ok",
		Queue:   queueList,
		Active:  activeList,
		Version: s.hub.SessionVersion,
	}
}

// GetMessages 分页查询会话历史消息。
func (s *GrpcSessionServer) GetMessages(ctx context.Context, req *pb.GetMessagesRequest) (*pb.GetMessagesResponse, error) {
	page := int(req.Page)
	pageSize := int(req.PageSize)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	if s.hub.MessageModel == nil {
		return &pb.GetMessagesResponse{Code: 60005, Msg: "服务未初始化"}, nil
	}

	messages, err := s.hub.MessageModel.FindBySessionId(ctx, uint64(req.SessionId), offset, pageSize)
	if err != nil {
		return &pb.GetMessagesResponse{Code: 60005, Msg: "查询失败"}, nil
	}

	total, _ := s.hub.MessageModel.CountBySessionId(ctx, uint64(req.SessionId))

	// 从 Hub 获取访客和坐席名称
	s.hub.RLock()
	var visitorName, staffName string
	if sess, ok := s.hub.Sessions[req.SessionId]; ok {
		visitorName = sess.VisitorName
		if sess.StaffID > 0 {
			if agent, aok := s.hub.Clients[sess.StaffID]; aok {
				staffName = agent.Name
			}
		}
	}
	s.hub.RUnlock()

	list := make([]*pb.MessageInfo, 0, len(messages))
	for _, msg := range messages {
		fromName := ""
		switch msg.FromType {
		case 1:
			fromName = visitorName
		case 2:
			fromName = staffName
		}

		contentStr := msg.Content
		if !json.Valid([]byte(contentStr)) {
			contentStr = `"` + contentStr + `"`
		}

		list = append(list, &pb.MessageInfo{
			MsgId:     int64(msg.MsgId),
			SessionId: int64(msg.SessionId),
			Type:      int32(msg.Type),
			FromType:  int32(msg.FromType),
			FromId:    msg.FromId,
			FromName:  fromName,
			Content:   contentStr,
			Status:    int32(msg.Status),
			SendTime:  int64(msg.SendTime),
		})
	}

	return &pb.GetMessagesResponse{
		Code:     0,
		Msg:      "ok",
		List:     list,
		Total:    int64(total),
		Page:     int32(page),
		PageSize: int32(pageSize),
	}, nil
}

// AcceptSession 坐席通过 gRPC 接起会话（WebSocket 断开时的后备方案）。
func (s *GrpcSessionServer) AcceptSession(ctx context.Context, req *pb.AcceptSessionRequest) (*pb.AcceptSessionResponse, error) {
	if req.SessionId == 0 || req.StaffId == 0 {
		return &pb.AcceptSessionResponse{Code: 60001, Msg: "参数错误"}, nil
	}

	s.hub.Mu.Lock()
	session, ok := s.hub.Sessions[req.SessionId]
	if !ok {
		s.hub.Mu.Unlock()
		return &pb.AcceptSessionResponse{Code: 60003, Msg: "会话不存在"}, nil
	}
	if session.Status != 0 {
		s.hub.Mu.Unlock()
		return &pb.AcceptSessionResponse{Code: 60004, Msg: "会话状态不允许接起"}, nil
	}

	session.Status = 1
	session.StaffID = req.StaffId
	session.QueuePosition = 0
	session.Version = s.hub.SessionVersion + 1
	s.hub.SessionVersion++

	// 从排队队列移除
	for i, sid := range s.hub.VisitorQueue {
		if sid == req.SessionId {
			s.hub.VisitorQueue = append(s.hub.VisitorQueue[:i], s.hub.VisitorQueue[i+1:]...)
			break
		}
	}

	// 关联坐席到会话
	if agent, aok := s.hub.Clients[req.StaffId]; aok {
		agent.SessionIDs[req.SessionId] = true
	}
	info := session.ToInfo()
	s.hub.Mu.Unlock()

	// 持久化到 DB
	if s.hub.SessionModel != nil {
		_ = s.hub.SessionModel.UpdateStatus(ctx, uint64(req.SessionId), 1, uint64(req.StaffId))
	}

	// 通知坐席刷新
	s.hub.NotifyAgentsRefresh()

	logx.Infow("Session accepted via gRPC",
		logx.Field("session_id", req.SessionId),
		logx.Field("staff_id", req.StaffId))

	return &pb.AcceptSessionResponse{
		Code: 0,
		Msg:  "ok",
		Data: &pb.SessionInfo{
			SessionId:       info.SessionID,
			VisitorId:       info.VisitorID,
			VisitorName:     info.VisitorName,
			VisitorAvatar:   info.VisitorAvatar,
			StaffId:         info.StaffID,
			Status:          int32(info.Status),
			Channel:         int32(info.Channel),
			QueuePosition:   int32(info.QueuePosition),
			LastMessage:     info.LastMessage,
			LastMessageTime: info.LastMessageTime,
		},
	}, nil
}

// extractText 从 JSON content 中提取文本预览。
func extractText(contentJSON string, maxLen int) string {
	if contentJSON == "" {
		return "[消息]"
	}
	// 尝试解析纯文本
	if len(contentJSON) >= 2 && contentJSON[0] == '"' && contentJSON[len(contentJSON)-1] == '"' {
		contentJSON = contentJSON[1 : len(contentJSON)-1]
	}
	runes := []rune(contentJSON)
	if len(runes) > maxLen {
		return string(runes[:maxLen]) + "..."
	}
	if contentJSON == "" {
		return "[消息]"
	}
	return contentJSON
}
