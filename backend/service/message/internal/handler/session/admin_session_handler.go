// Package session 管理端会话 HTTP 处理器。
// 提供会话列表查询、消息历史查询、坐席接起会话等管理端 API。
package session

import (
	"github.com/goccy/go-json"
	sessionlogic "message/internal/logic/session"
	"message/internal/ws"
	"net/http"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
)

// AdminSessionsHandler 获取会话列表（排队 + 进行中）。
// GET /api/v1/admin/sessions?since=0
// since=0（默认）：全量查询 DB；since>0：VT 增量查询，仅返回 Version > since 的会话。
func AdminSessionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)

	hub := ws.DefaultHub
	if hub.SessionModel == nil || hub.MessageModel == nil || hub.VisitorModel == nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60005, "msg": "服务未初始化"})
		return
	}

	l := sessionlogic.NewAdminSessionListLogic(r.Context(),
		hub.SessionModel, hub.MessageModel, hub.VisitorModel)
	resp, err := l.List(since)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60005, "msg": "查询会话列表失败"})
		return
	}

	json.NewEncoder(w).Encode(resp)
}

// AdminSessionMessagesHandler 获取指定会话的历史消息。
// GET /api/v1/admin/sessions/:id/messages?page=1&page_size=50
func AdminSessionMessagesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	// 从 path 提取 session_id: /api/v1/admin/sessions/:id/messages
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/admin/sessions/")
	parts := strings.Split(path, "/")
	if len(parts) < 2 || parts[1] != "messages" {
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60001, "msg": "路径错误"})
		return
	}
	sessionID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || sessionID == 0 {
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60001, "msg": "会话 ID 无效"})
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}

	l := sessionlogic.NewAdminSessionMessagesLogic(r.Context())
	resp, err := l.List(sessionID, page, pageSize)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60005, "msg": "查询消息列表失败"})
		return
	}

	json.NewEncoder(w).Encode(resp)
}

// AdminAcceptSessionHandler 坐席通过 HTTP 接起会话（WebSocket 断开时的后备方案）。
// POST /api/v1/admin/sessions/:id/accept
func AdminAcceptSessionHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	var req struct {
		SessionID int64 `json:"session_id"`
		StaffID   int64 `json:"staff_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SessionID == 0 || req.StaffID == 0 {
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60001, "msg": "参数错误"})
		return
	}

	hub := ws.DefaultHub
	hub.Mu.Lock()
	session, ok := hub.Sessions[req.SessionID]
	if !ok {
		hub.Mu.Unlock()
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60003, "msg": "会话不存在"})
		return
	}
	if session.Status != 0 {
		hub.Mu.Unlock()
		json.NewEncoder(w).Encode(map[string]interface{}{"code": 60004, "msg": "会话状态不允许接起"})
		return
	}

	session.Status = 1
	session.StaffID = req.StaffID
	session.QueuePosition = 0
	session.Version = hub.SessionVersion + 1
	hub.SessionVersion++

	// 从排队队列移除
	for i, sid := range hub.VisitorQueue {
		if sid == req.SessionID {
			hub.VisitorQueue = append(hub.VisitorQueue[:i], hub.VisitorQueue[i+1:]...)
			break
		}
	}

	// 关联坐席到会话
	if agent, ok := hub.Clients[req.StaffID]; ok {
		agent.SessionIDs[req.SessionID] = true
	}
	info := session.ToInfo()
	hub.Mu.Unlock()

	// 持久化到 DB
	if hub.SessionModel != nil {
		_ = hub.SessionModel.UpdateStatus(r.Context(), uint64(req.SessionID), 1, uint64(req.StaffID))
	}

	// 通知坐席刷新
	hub.NotifyAgentsRefresh()

	logx.Infow("Session accepted via HTTP",
		logx.Field("session_id", req.SessionID),
		logx.Field("staff_id", req.StaffID))

	json.NewEncoder(w).Encode(map[string]interface{}{"code": 0, "msg": "ok", "data": info})
}
