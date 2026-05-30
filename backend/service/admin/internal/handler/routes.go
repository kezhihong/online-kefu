package handler

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	admin "admin/internal/handler/admin"
	"admin/internal/middleware"
	"admin/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	auth := middleware.NewAuthMiddleware(serverCtx.Config.JWT.Secret, func(ctx context.Context, adminId int64, tokenVersion int) bool {
		admin, err := serverCtx.KfAdminModel.FindOne(ctx, uint64(adminId))
		if err != nil {
			return false
		}
		return int(admin.TokenVersion) == tokenVersion && admin.Status == 1 && admin.IsDelete == 0
	})

	// ===== 管理后台 API（/api/v1 前缀） =====
	server.AddRoutes(
		[]rest.Route{
			// Public
			{Method: http.MethodPost, Path: "/admin/login", Handler: admin.LoginHandler(serverCtx)},

			// Protected
			{Method: http.MethodPost, Path: "/admin/logout", Handler: admin.LogoutHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/password", Handler: admin.ChangePasswordHandler(serverCtx)},
			{Method: http.MethodGet, Path: "/admin/dashboard/stats", Handler: admin.DashboardHandler(serverCtx)},

			// Permission
			{Method: http.MethodGet, Path: "/admin/permission/tree", Handler: admin.PermissionTreeHandler(serverCtx)},
			{Method: http.MethodPost, Path: "/admin/permission/create", Handler: admin.PermissionCreateHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/permission/:id", Handler: admin.PermissionUpdateHandler(serverCtx)},
			{Method: http.MethodDelete, Path: "/admin/permission/:id", Handler: admin.PermissionDeleteHandler(serverCtx)},

			// Role
			{Method: http.MethodGet, Path: "/admin/role/list", Handler: admin.RoleListHandler(serverCtx)},
			{Method: http.MethodGet, Path: "/admin/role/:id", Handler: admin.RoleDetailHandler(serverCtx)},
			{Method: http.MethodPost, Path: "/admin/role/create", Handler: admin.RoleCreateHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/role/:id", Handler: admin.RoleUpdateHandler(serverCtx)},
			{Method: http.MethodDelete, Path: "/admin/role/:id", Handler: admin.RoleDeleteHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/role/:id/permissions", Handler: admin.RoleAssignPermissionHandler(serverCtx)},

			// Admin user
			{Method: http.MethodGet, Path: "/admin/user/list", Handler: admin.AdminListHandler(serverCtx)},
			{Method: http.MethodGet, Path: "/admin/user/:id", Handler: admin.AdminDetailHandler(serverCtx)},
			{Method: http.MethodPost, Path: "/admin/user/create", Handler: admin.AdminCreateHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/user/:id", Handler: admin.AdminUpdateHandler(serverCtx)},
			{Method: http.MethodDelete, Path: "/admin/user/:id", Handler: admin.AdminDeleteHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/user/:id/status", Handler: admin.AdminStatusHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/user/:id/roles", Handler: admin.AdminAssignRoleHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/user/:id/enable-agent", Handler: admin.AdminEnableAgentHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/user/:id/force-logout", Handler: admin.AdminForceLogoutHandler(serverCtx)},

			// Staff
			{Method: http.MethodGet, Path: "/admin/staff/list", Handler: admin.StaffListHandler(serverCtx)},
			{Method: http.MethodGet, Path: "/admin/staff/:id", Handler: admin.StaffDetailHandler(serverCtx)},
			{Method: http.MethodPost, Path: "/admin/staff/create", Handler: admin.StaffCreateHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/staff/:id", Handler: admin.StaffUpdateHandler(serverCtx)},
			{Method: http.MethodDelete, Path: "/admin/staff/:id", Handler: admin.StaffDeleteHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/staff/:id/status", Handler: admin.StaffStatusHandler(serverCtx)},

			// Config
			{Method: http.MethodGet, Path: "/admin/config/list", Handler: admin.ConfigListHandler(serverCtx)},
			{Method: http.MethodPost, Path: "/admin/config/create", Handler: admin.ConfigCreateHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/config/:id", Handler: admin.ConfigUpdateHandler(serverCtx)},
			{Method: http.MethodDelete, Path: "/admin/config/:id", Handler: admin.ConfigDeleteHandler(serverCtx)},

			// Announcement
			{Method: http.MethodGet, Path: "/admin/announcement/list", Handler: admin.AnnouncementListHandler(serverCtx)},
			{Method: http.MethodGet, Path: "/admin/announcement/:id", Handler: admin.AnnouncementDetailHandler(serverCtx)},
			{Method: http.MethodPost, Path: "/admin/announcement/create", Handler: admin.AnnouncementCreateHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/announcement/:id", Handler: admin.AnnouncementUpdateHandler(serverCtx)},
			{Method: http.MethodDelete, Path: "/admin/announcement/:id", Handler: admin.AnnouncementDeleteHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/announcement/:id/publish", Handler: admin.AnnouncementPublishHandler(serverCtx)},

			// Tag
			{Method: http.MethodGet, Path: "/admin/tag/list", Handler: admin.TagListHandler(serverCtx)},
			{Method: http.MethodPost, Path: "/admin/tag/create", Handler: admin.TagCreateHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/tag/:id", Handler: admin.TagUpdateHandler(serverCtx)},
			{Method: http.MethodDelete, Path: "/admin/tag/:id", Handler: admin.TagDeleteHandler(serverCtx)},

			// Quick reply category
			{Method: http.MethodGet, Path: "/admin/quick-reply/category/tree", Handler: admin.QuickReplyCategoryTreeHandler(serverCtx)},
			{Method: http.MethodPost, Path: "/admin/quick-reply/category/create", Handler: admin.QuickReplyCategoryCreateHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/quick-reply/category/:id", Handler: admin.QuickReplyCategoryUpdateHandler(serverCtx)},
			{Method: http.MethodDelete, Path: "/admin/quick-reply/category/:id", Handler: admin.QuickReplyCategoryDeleteHandler(serverCtx)},

			// Quick reply
			{Method: http.MethodGet, Path: "/admin/quick-reply/list", Handler: admin.QuickReplyListHandler(serverCtx)},
			{Method: http.MethodPost, Path: "/admin/quick-reply/create", Handler: admin.QuickReplyCreateHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/quick-reply/:id", Handler: admin.QuickReplyUpdateHandler(serverCtx)},
			{Method: http.MethodDelete, Path: "/admin/quick-reply/:id", Handler: admin.QuickReplyDeleteHandler(serverCtx)},

			// Work order
			{Method: http.MethodGet, Path: "/admin/work-order/list", Handler: admin.WorkOrderListHandler(serverCtx)},
			{Method: http.MethodGet, Path: "/admin/work-order/:id", Handler: admin.WorkOrderDetailHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/work-order/:id/assign", Handler: admin.WorkOrderAssignHandler(serverCtx)},
			{Method: http.MethodPut, Path: "/admin/work-order/:id/close", Handler: admin.WorkOrderCloseHandler(serverCtx)},

			// Log
			{Method: http.MethodGet, Path: "/admin/log/list", Handler: admin.LogListHandler(serverCtx)},
			{Method: http.MethodDelete, Path: "/admin/log/:id", Handler: admin.LogDeleteHandler(serverCtx)},
			{Method: http.MethodPost, Path: "/admin/log/batch-delete", Handler: admin.LogBatchDeleteHandler(serverCtx)},
		},
		rest.WithPrefix("/api/v1"),
	)

	// 鉴权中间件（管理后台 API）
	server.Use(func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path
			fmt.Printf("路由地址:%v", r.URL.Path)
			// 公开端点跳过鉴权
			if path == "/api/v1/admin/login" {
				next(w, r)
				return
			}
			// 管理后台 API：JWT 鉴权
			if strings.HasPrefix(path, "/api/v1/admin/") {
				auth.Handle(next)(w, r)
				return
			}
			next(w, r)
		}
	})
}
