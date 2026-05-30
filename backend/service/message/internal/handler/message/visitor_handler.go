package message

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/goccy/go-json"
	"github.com/zeromicro/go-zero/core/logx"

	"message/internal/model"
	"message/internal/svc"
	"message/internal/ws"
)

// VisitorRegisterRequest 访客注册
type VisitorRegisterRequest struct {
	Nickname string `json:"nickname"`
}

// VisitorRegisterResponse 访客注册响应
type VisitorRegisterResponse struct {
	Code int                    `json:"code"`
	Msg  string                 `json:"msg"`
	Data map[string]interface{} `json:"data"`
}

// VisitorRegisterHandler 访客注册接口
// POST /api/v1/visitor/register
func VisitorRegisterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		var req VisitorRegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			json.NewEncoder(w).Encode(VisitorRegisterResponse{Code: 60001, Msg: "参数错误"})
			return
		}

		if req.Nickname == "" {
			json.NewEncoder(w).Encode(VisitorRegisterResponse{Code: 60002, Msg: "昵称不能为空"})
			return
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
		_, _ = svcCtx.KfVisitorModel.Insert(context.Background(), &model.KfVisitor{
			VisitorId:         uint64(visitorID),
			Nickname:          req.Nickname,
			LastVisitTime:     now,
			TotalSessionCount: 1,
			CreatedAt:         now,
			UpdatedAt:         now,
		})
		// 持久化：将会话写入 DB
		_, _ = svcCtx.KfSessionModel.Insert(context.Background(), &model.KfSession{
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

		json.NewEncoder(w).Encode(VisitorRegisterResponse{
			Code: 0,
			Msg:  "ok",
			Data: map[string]interface{}{
				"visitor_id":     visitorID,
				"session_id":     sessionID,
				"status":         0,
				"queue_position": pos,
				"queue_count":    pos,
			},
		})
	}
}

// VisitorSessionHandler 查询访客会话状态
// GET /api/v1/visitor/session/:id
func VisitorSessionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		// 从 query 参数或路径提取 session ID
		sidStr := r.URL.Query().Get("id")
		if sidStr == "" {
			// 从路径提取: /api/v1/visitor/session/123
			path := strings.TrimPrefix(r.URL.Path, "/api/v1/visitor/session/")
			path = strings.TrimSuffix(path, "/")
			sidStr = path
		}
		sessionID, err := strconv.ParseInt(sidStr, 10, 64)
		if err != nil || sessionID == 0 {
			json.NewEncoder(w).Encode(map[string]interface{}{"code": 60001, "msg": "参数错误"})
			return
		}

		ws.DefaultHub.RLock()
		session, ok := ws.DefaultHub.Sessions[sessionID]
		ws.DefaultHub.RUnlock()

		if !ok {
			json.NewEncoder(w).Encode(map[string]interface{}{"code": 60003, "msg": "会话不存在"})
			return
		}

		info := session.ToInfo()

		// 计算排队位置
		ws.DefaultHub.RLock()
		queuePos := 0
		for i, sid := range ws.DefaultHub.VisitorQueue {
			if sid == sessionID {
				queuePos = i + 1
				break
			}
		}
		queueCount := len(ws.DefaultHub.VisitorQueue)
		ws.DefaultHub.RUnlock()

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
}
