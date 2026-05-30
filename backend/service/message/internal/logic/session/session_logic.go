// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package session

import (
	"context"
	"message/internal/model"
	"message/internal/ws"
	"time"

	"message/internal/svc"
	"message/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SessionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SessionLogic {
	return &SessionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SessionLogic) Session(req *types.VisitorRegisterRequest) (resp *types.SuccessResponse, err error) {

	if req.Nickname == "" {
		return &types.SuccessResponse{Code: 60002, Msg: "昵称不能为空", Data: nil}, nil
	}

	visitorID := ws.NewSessionID()
	sessionID := ws.NewSessionID() + 1

	// 创建会话（排队中）
	session := &ws.Session{
		SessionID:     sessionID,
		VisitorID:     visitorID,
		VisitorName:   req.Nickname,
		VisitorAvatar: "",
		Status:        0,
		Channel:       0,
		CreatedAt:     time.Now().Unix(),
	}

	hub := ws.DefaultHub
	hub.Mu.Lock()
	hub.Sessions[sessionID] = session
	hub.VisitorQueue = append(hub.VisitorQueue, sessionID)
	pos := len(hub.VisitorQueue)
	now := uint64(time.Now().Unix())
	// 收集当前在线坐席
	agents := make([]int64, len(hub.AgentQueue))
	copy(agents, hub.AgentQueue)
	hub.Mu.Unlock()

	//异步会导致查不到会话
	// 持久化：将访客写入 DB
	_, _ = l.svcCtx.KfVisitorModel.Insert(context.Background(), &model.KfVisitor{
		VisitorId:         uint64(visitorID),
		Nickname:          req.Nickname,
		LastVisitTime:     now,
		TotalSessionCount: 1,
		CreatedAt:         now,
		UpdatedAt:         now,
	})
	// 持久化：将会话写入 DB
	_, _ = l.svcCtx.KfSessionModel.Insert(context.Background(), &model.KfSession{
		SessionId:     uint64(sessionID),
		VisitorId:     uint64(visitorID),
		StaffId:       0,
		Status:        0,
		Channel:       0,
		Source:        0,
		QueuePosition: uint64(pos),
		CreatedAt:     now,
		UpdatedAt:     now,
	})

	// 通知所有在线坐席刷新会话列表
	hub.NotifyAgentsRefresh()

	logx.Infow("Visitor registered",
		logx.Field("visitor_id", visitorID),
		logx.Field("session_id", sessionID),
		logx.Field("nickname", req.Nickname),
		logx.Field("queue_position", pos))

	return &types.SuccessResponse{Code: 0, Msg: "", Data: map[string]interface{}{
		"visitor_id":     visitorID,
		"session_id":     sessionID,
		"status":         0,
		"queue_position": pos,
		"queue_count":    pos,
	}}, nil

}
