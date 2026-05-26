// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package admin

import (
	"net/http"

	"admin/internal/logic/admin"
	"admin/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func QuickReplyCategoryTreeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := admin.NewQuickReplyCategoryTreeLogic(r.Context(), svcCtx)
		resp, err := l.QuickReplyCategoryTree()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
