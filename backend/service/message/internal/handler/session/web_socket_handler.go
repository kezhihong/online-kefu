// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package session

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"message/internal/logic/session"
	"message/internal/svc"
	"message/internal/types"
)

func WebSocketHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.VisitorRegisterRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := session.NewWebSocketLogic(r.Context(), svcCtx)
		resp, err := l.WebSocket(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
