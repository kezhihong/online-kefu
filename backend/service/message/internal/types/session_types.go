// 会话相关类型定义（非 goctl 生成，手动维护）
package types

// SessionInfo 会话信息视图，用于 HTTP 响应和 WebSocket 消息推送。
// 数据来源：kf_session（基础字段）+ kf_visitor（访客昵称/头像）+ kf_message（最新消息/未读数）+ Hub（排队位置）。
type SessionInfo struct {
	SessionID       int64  `json:"session_id"`        // 会话 ID
	VisitorID       int64  `json:"visitor_id"`        // 访客 ID
	VisitorName     string `json:"visitor_name"`      // 访客昵称（来自 kf_visitor）
	VisitorAvatar   string `json:"visitor_avatar"`    // 访客头像 URL（来自 kf_visitor）
	StaffID         int64  `json:"staff_id"`          // 当前分配的坐席 ID（0=未分配）
	Status          int    `json:"status"`            // 会话状态：0=排队 1=进行中 2=已结束
	Channel         int    `json:"channel"`           // 接入渠道
	QueuePosition   int    `json:"queue_position"`    // 排队位置（1-based，0=不在排队中）
	LastMessage     string `json:"last_message"`      // 最新一条消息文本预览
	LastMessageTime int64  `json:"last_message_time"` // 最新一条消息时间（Unix 秒）
	Unread          int    `json:"unread"`            // 未读消息数
}

// SessionListData 会话列表响应数据
type SessionListData struct {
	Queue   []SessionInfo `json:"queue"`   // 排队中的会话列表
	Active  []SessionInfo `json:"active"`  // 进行中的会话列表
	Version int64         `json:"version"` // 当前全局版本号，用于 VT 增量同步
}

// SessionListResponse 会话列表 HTTP 响应
type SessionListResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data SessionListData `json:"data"`
}

// AcceptSessionRequest 坐席接入会话请求
type AcceptSessionRequest struct {
	SessionID int64 `json:"session_id"`
	StaffID   int64 `json:"staff_id"`
}

// AcceptSessionResponse 坐席接入会话响应
type AcceptSessionResponse struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data SessionInfo `json:"data"`
}

// MessageInfo 消息信息视图，用于 HTTP 响应。
type MessageInfo struct {
	MsgID     int64  `json:"msg_id"`     // 消息 ID
	SessionID int64  `json:"session_id"` // 会话 ID
	Type      int    `json:"type"`       // 消息类型：1=文本…
	FromType  int    `json:"from_type"`  // 发送方类型：1=客户 2=坐席
	FromID    string `json:"from_id"`    // 发送方 ID
	FromName  string `json:"from_name"`  // 发送方名称
	Content   string `json:"content"`    // 消息内容（JSON 字符串）
	Status    int    `json:"status"`     // 状态
	SendTime  int64  `json:"send_time"`  // 发送时间
}

// MessageListData 消息列表响应数据
type MessageListData struct {
	List     []MessageInfo `json:"list"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

// MessageListResponse 消息列表 HTTP 响应
type MessageListResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data MessageListData `json:"data"`
}
