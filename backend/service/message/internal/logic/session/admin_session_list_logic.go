// Package session 会话业务逻辑层。
package session

import (
	"context"

	"message/internal/model"
	"message/internal/types"
	"message/internal/ws"

	"github.com/zeromicro/go-zero/core/logx"
)

// AdminSessionListLogic 管理端会话列表查询逻辑（全量 DB + VT 增量 Hub）。
type AdminSessionListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *ServiceContext
}

// ServiceContext 会话逻辑层依赖（注入 Hub 和 Model）。
type ServiceContext struct {
	SessionModel model.KfSessionModel
	MessageModel model.KfMessageModel
	VisitorModel model.KfVisitorModel
}

// NewAdminSessionListLogic 创建管理端会话列表逻辑实例。
func NewAdminSessionListLogic(ctx context.Context, sessionModel model.KfSessionModel, messageModel model.KfMessageModel, visitorModel model.KfVisitorModel) *AdminSessionListLogic {
	return &AdminSessionListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: &ServiceContext{SessionModel: sessionModel, MessageModel: messageModel, VisitorModel: visitorModel},
	}
}

// List 查询会话列表。since=0 时全量查询 DB，since>0 时 VT 增量查询 Hub 内存。
func (l *AdminSessionListLogic) List(since int64) (*types.SessionListResponse, error) {
	if since > 0 {
		return l.listIncremental(since)
	}
	return l.listFull()
}

// listFull 全量查询：从 DB 加载所有未关闭会话，关联访客/最新消息/Hub 排队位置。
func (l *AdminSessionListLogic) listFull() (*types.SessionListResponse, error) {
	sessions, err := l.svcCtx.SessionModel.FindOpenSessions(l.ctx)
	if err != nil {
		l.Errorf("FindOpenSessions error: %v", err)
		return nil, err
	}

	if len(sessions) == 0 {
		return &types.SessionListResponse{
			Code: 0,
			Msg:  "ok",
			Data: types.SessionListData{
				Queue:   []types.SessionInfo{},
				Active:  []types.SessionInfo{},
				Version: ws.DefaultHub.SessionVersion,
			},
		}, nil
	}

	// 收集访客 ID，批量查询
	visitorIDs := make([]uint64, 0, len(sessions))
	visitorIDSet := make(map[uint64]bool)
	sessionIDs := make([]uint64, 0, len(sessions))
	for _, s := range sessions {
		sessionIDs = append(sessionIDs, s.SessionId)
		if s.VisitorId > 0 && !visitorIDSet[s.VisitorId] {
			visitorIDs = append(visitorIDs, s.VisitorId)
			visitorIDSet[s.VisitorId] = true
		}
	}

	visitorMap, err := l.svcCtx.VisitorModel.FindByIds(l.ctx, visitorIDs)
	if err != nil {
		l.Errorf("FindVisitors error: %v", err)
		visitorMap = map[uint64]*model.KfVisitor{}
	}

	latestMsgMap, err := l.svcCtx.MessageModel.FindLatestBySessionIds(l.ctx, sessionIDs)
	if err != nil {
		l.Errorf("FindLatestMessages error: %v", err)
		latestMsgMap = map[uint64]*model.SessionLastMessage{}
	}

	// 从 Hub 获取实时排队位置
	hub := ws.DefaultHub
	hub.RLock()
	queuePosMap := make(map[int64]int, len(hub.VisitorQueue))
	for i, sid := range hub.VisitorQueue {
		queuePosMap[sid] = i + 1
	}
	hub.RUnlock()

	// 组装响应数据
	queueList := make([]types.SessionInfo, 0)
	activeList := make([]types.SessionInfo, 0)

	for _, s := range sessions {
		info := types.SessionInfo{
			SessionID: int64(s.SessionId),
			VisitorID: int64(s.VisitorId),
			StaffID:   int64(s.StaffId),
			Status:    int(s.Status),
			Channel:   int(s.Channel),
		}

		if v, ok := visitorMap[s.VisitorId]; ok {
			info.VisitorName = v.Nickname
			info.VisitorAvatar = v.Avatar
		}

		if msg, ok := latestMsgMap[s.SessionId]; ok {
			info.LastMessage = extractMessagePreview(msg.Content)
			info.LastMessageTime = int64(msg.SendTime)
		} else {
			info.LastMessage = ""
			info.LastMessageTime = int64(s.CreatedAt)
		}

		if s.Status == 0 {
			if pos, ok := queuePosMap[int64(s.SessionId)]; ok {
				info.QueuePosition = pos
			}
		}

		switch s.Status {
		case 0:
			queueList = append(queueList, info)
		case 1:
			activeList = append(activeList, info)
		}
	}

	l.Infow("Session list queried from DB",
		logx.Field("total", len(sessions)),
		logx.Field("queue_count", len(queueList)),
		logx.Field("active_count", len(activeList)))

	return &types.SessionListResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.SessionListData{
			Queue:   queueList,
			Active:  activeList,
			Version: ws.DefaultHub.SessionVersion,
		},
	}, nil
}

// listIncremental 从 Hub 内存中返回 Version > since 的会话，实现 VT 增量同步。
func (l *AdminSessionListLogic) listIncremental(since int64) (*types.SessionListResponse, error) {
	hub := ws.DefaultHub
	hub.RLock()
	queueList := make([]types.SessionInfo, 0)
	activeList := make([]types.SessionInfo, 0)

	for _, s := range hub.Sessions {
		if s.Version <= since {
			continue
		}
		info := s.ToInfo()
		switch s.Status {
		case 0:
			queueList = append(queueList, info)
		case 1:
			activeList = append(activeList, info)
		}
	}
	version := hub.SessionVersion
	hub.RUnlock()

	l.Infow("Session list incremental",
		logx.Field("since", since),
		logx.Field("version", version),
		logx.Field("queue_count", len(queueList)),
		logx.Field("active_count", len(activeList)))

	return &types.SessionListResponse{
		Code: 0,
		Msg:  "ok",
		Data: types.SessionListData{
			Queue:   queueList,
			Active:  activeList,
			Version: version,
		},
	}, nil
}

// extractMessagePreview 从 JSON content 中提取文本预览（截取前 50 字符）。
func extractMessagePreview(contentJSON string) string {
	if contentJSON == "" {
		return "[消息]"
	}
	contentJSON = trimJSONString(contentJSON)
	if len([]rune(contentJSON)) > 50 {
		return string([]rune(contentJSON)[:50]) + "..."
	}
	if contentJSON == "" {
		return "[消息]"
	}
	return contentJSON
}

// trimJSONString 去除 JSON 字符串的引号和转义。
func trimJSONString(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}
