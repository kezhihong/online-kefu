// Package session 访客端 HTTP 处理器。
// 提供访客注册、会话状态查询等访客端 API。
package session

import (
	"context"
	"github.com/goccy/go-json"
	"message/internal/model"
	"message/internal/ws"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// VisitorRegisterHandler 访客注册接口（HTTP，用于 H5 访客端在连接 WebSocket 之前注册）。
// POST /api/v1/visitor/register
func VisitorRegisterHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var req struct {
		Nickname string `json:"nickname"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Nickname == "" {
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60002, "msg": "昵称不能为空"})
		return
	}

	visitorID := ws.NewSessionID()
	sessionID := ws.NewSessionID() + 1

	hub := ws.DefaultHub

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

	hub.Mu.Lock()
	hub.Sessions[sessionID] = session
	hub.VisitorQueue = append(hub.VisitorQueue, sessionID)
	pos := len(hub.VisitorQueue)
	hub.Mu.Unlock()

	now := uint64(time.Now().Unix())

	// 持久化（同步，确保后续查询可用）
	if hub.VisitorModel != nil {
		_, _ = hub.VisitorModel.Insert(context.Background(), &model.KfVisitor{
			VisitorId:         uint64(visitorID),
			Nickname:          req.Nickname,
			LastVisitTime:     now,
			TotalSessionCount: 1,
			CreatedAt:         now,
			UpdatedAt:         now,
		})
	}
	if hub.SessionModel != nil {
		_, _ = hub.SessionModel.Insert(context.Background(), &model.KfSession{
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
	}

	// 通知在线坐席刷新
	hub.NotifyAgentsRefresh()

	logx.Infow("Visitor registered via HTTP",
		logx.Field("visitor_id", visitorID),
		logx.Field("session_id", sessionID),
		logx.Field("nickname", req.Nickname),
		logx.Field("queue_position", pos))

	json.NewEncoder(w).Encode(map[string]interface{}{
		"code": 0,
		"msg":  "ok",
		"data": map[string]interface{}{
			"visitor_id":     visitorID,
			"session_id":     sessionID,
			"status":         0,
			"queue_position": pos,
			"queue_count":    pos,
		},
	})
}

// VisitorSessionHandler 查询访客会话状态（HTTP，用于 H5 访客端查询自己的会话状态）。
// GET /api/v1/visitor/session/:id
func VisitorSessionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	// 从路径提取 session_id: /api/v1/visitor/session/:id
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/visitor/session/")
	path = strings.TrimSuffix(path, "/")
	sidStr := r.URL.Query().Get("id")
	if sidStr == "" {
		sidStr = path
	}
	sessionID, err := strconv.ParseInt(sidStr, 10, 64)
	if err != nil || sessionID == 0 {
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60001, "msg": "参数错误"})
		return
	}

	hub := ws.DefaultHub
	hub.RLock()
	session, ok := hub.Sessions[sessionID]
	hub.RUnlock()

	if !ok {
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60003, "msg": "会话不存在"})
		return
	}

	info := session.ToInfo()

	// 计算排队位置
	hub.RLock()
	queuePos := 0
	for i, sid := range hub.VisitorQueue {
		if sid == sessionID {
			queuePos = i + 1
			break
		}
	}
	queueCount := len(hub.VisitorQueue)
	hub.RUnlock()

	info.QueuePosition = queuePos

	json.NewEncoder(w).Encode(map[string]interface{}{
		"code": 0,
		"msg":  "ok",
		"data": map[string]interface{}{
			"session":        info,
			"queue_position": queuePos,
			"queue_count":    queueCount,
		},
	})
}
