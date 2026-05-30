package ws

import (
	"bufio"
	ws "github.com/gobwas/ws"
	"github.com/gobwas/ws/wsutil"
	"github.com/goccy/go-json"
	"github.com/zeromicro/go-zero/core/logx"
	"net"
	"net/http"
	"strconv"
)

// WebSocketHandler 升级 HTTP 连接为 WebSocket
// 路由: /api/v1/ws?token=xxx&staff_id=123&visitor=0
func WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	logx.Infow("WS: new connection attempt",
		logx.Field("path", r.URL.Path),
		logx.Field("query", r.URL.RawQuery),
		logx.Field("upgrade", r.Header.Get("Upgrade")))

	token := r.URL.Query().Get("token")
	// 访客端可以不传 token（开发环境），坐席端需要 token
	visitorStr := r.URL.Query().Get("visitor")
	staffIDStr := r.URL.Query().Get("staff_id")
	visitorIDStr := r.URL.Query().Get("visitor_id")

	if token == "" && visitorStr != "1" {
		http.Error(w, "missing token", http.StatusUnauthorized)
		return
	}

	conn, _, _, err := ws.UpgradeHTTP(r, w)
	if err != nil {
		logx.Errorw("WS upgrade failed",
			logx.Field("err", err),
			logx.Field("path", r.URL.Path))
		http.Error(w, "WebSocket upgrade failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// 使用 1KB 缓冲区替代默认 4KB，单连接节省 6KB 内存。
	// 客服聊天消息通常 < 512 字节，超过缓冲区仅多一次 syscall，不影响正确性。
	br := bufio.NewReaderSize(conn, 1024)
	bw := bufio.NewWriterSize(conn, 1024)
	rw := bufio.NewReadWriter(br, bw)
	wrapper := &wsConnWrapper{conn: conn, rw: rw}
	logx.Infow("WS: upgrade successful", logx.Field("visitor", visitorStr), logx.Field("staff_id", staffIDStr))

	var clientType ClientType
	var clientID int64
	var clientName string

	if visitorStr == "1" {
		// H5 访客
		clientType = ClientVisitor
		if visitorIDStr != "" {
			clientID, _ = strconv.ParseInt(visitorIDStr, 10, 64)
		}
		if clientID == 0 {
			clientID = NewSessionID()
		}
		clientName = "访客" + strconv.FormatInt(clientID%10000, 10)

		// 通知前端 visitor_id
		ack, _ := json.Marshal(WSMessage{
			Type: "connected",
			Data: mustMarshal(map[string]interface{}{
				"visitor_id": clientID,
			}),
		})
		wrapper.WriteMessage(1, ack) // 1 = TextMessage
	} else {
		// 坐席
		clientType = ClientAgent
		if staffIDStr != "" {
			clientID, _ = strconv.ParseInt(staffIDStr, 10, 64)
		}
		if clientID == 0 {
			clientID = NewSessionID()
		}
		clientName = "坐席" + strconv.FormatInt(clientID%10000, 10)

		ack, _ := json.Marshal(WSMessage{
			Type: "connected",
			Data: mustMarshal(map[string]interface{}{
				"agent_id": clientID,
			}),
		})
		wrapper.WriteMessage(1, ack) // 1 = TextMessage
	}

	client := &Client{
		ID:         clientID,
		Name:       clientName,
		Type:       clientType,
		Conn:       wrapper,
		Send:       make(chan []byte, 256),
		Hub:        DefaultHub,
		SessionIDs: make(map[int64]bool),
	}

	DefaultHub.Register <- client

	// 读写 pump
	go client.writePump()
	go client.readPump()
}

// wsConnWrapper 封装 gobwas/ws 连接，实现 WSConn 接口。
type wsConnWrapper struct {
	conn net.Conn
	rw   *bufio.ReadWriter
}

func (w *wsConnWrapper) ReadMessage() (int, []byte, error) {
	msg, op, err := wsutil.ReadClientData(w.rw)
	if err != nil {
		return 0, nil, err
	}
	return int(op), msg, nil
}

func (w *wsConnWrapper) WriteMessage(messageType int, data []byte) error {
	if err := wsutil.WriteServerMessage(w.rw, ws.OpCode(messageType), data); err != nil {
		return err
	}
	return w.rw.Flush()
}

func (w *wsConnWrapper) Close() error {
	return w.conn.Close()
}
