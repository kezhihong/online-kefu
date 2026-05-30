package session

import (
	"context"
	"github.com/goccy/go-json"
	"message/internal/types"
	"message/internal/ws"
	"strconv"

	"github.com/zeromicro/go-zero/core/logx"
)

// AdminSessionMessagesLogic 管理端会话消息列表查询逻辑。
type AdminSessionMessagesLogic struct {
	logx.Logger
	ctx context.Context
}

// NewAdminSessionMessagesLogic 创建管理端消息列表逻辑实例。
func NewAdminSessionMessagesLogic(ctx context.Context) *AdminSessionMessagesLogic {
	return &AdminSessionMessagesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
	}
}

// List 分页查询指定会话的历史消息（从 Hub.MessageModel），补充访客/坐席名称（从 Hub 内存）。
func (l *AdminSessionMessagesLogic) List(sessionID int64, page int, pageSize int) (*types.MessageListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize

	hub := ws.DefaultHub
	if hub.MessageModel == nil {
		return &types.MessageListResponse{
			Code: 0, Msg: "ok",
			Data: types.MessageListData{List: []types.MessageInfo{}, Total: 0, Page: page, PageSize: pageSize},
		}, nil
	}

	messages, err := hub.MessageModel.FindBySessionId(l.ctx, uint64(sessionID), offset, pageSize)
	if err != nil {
		l.Errorf("FindMessages error: %v", err)
		return nil, err
	}

	total, err := hub.MessageModel.CountBySessionId(l.ctx, uint64(sessionID))
	if err != nil {
		l.Errorf("CountMessages error: %v", err)
		total = 0
	}

	// 从 Hub 获取访客和坐席名称
	hub.RLock()
	var visitorName, staffName string
	if s, ok := hub.Sessions[sessionID]; ok {
		visitorName = s.VisitorName
		if agent, aok := hub.Clients[s.StaffID]; aok && s.StaffID > 0 {
			staffName = agent.Name
		}
	}
	hub.RUnlock()

	list := make([]types.MessageInfo, 0, len(messages))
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
			contentStr = strconv.Quote(contentStr)
		}

		list = append(list, types.MessageInfo{
			MsgID:     int64(msg.MsgId),
			SessionID: int64(msg.SessionId),
			Type:      int(msg.Type),
			FromType:  int(msg.FromType),
			FromID:    msg.FromId,
			FromName:  fromName,
			Content:   contentStr,
			Status:    int(msg.Status),
			SendTime:  int64(msg.SendTime),
		})
	}

	l.Infow("Session messages queried",
		logx.Field("session_id", sessionID),
		logx.Field("total", total),
		logx.Field("page", page),
		logx.Field("count", len(list)))

	return &types.MessageListResponse{
		Code: 0, Msg: "ok",
		Data: types.MessageListData{
			List:     list,
			Total:    total,
			Page:     page,
			PageSize: pageSize,
		},
	}, nil
}
