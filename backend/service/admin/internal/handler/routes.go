package handler

import (
	"context"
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

	allRoutes := []rest.Route{
		// Public
		{Method: http.MethodPost, Path: "/login", Handler: admin.LoginHandler(serverCtx)},

		// Protected
		{Method: http.MethodPost, Path: "/logout", Handler: admin.LogoutHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/password", Handler: admin.ChangePasswordHandler(serverCtx)},
		{Method: http.MethodGet, Path: "/dashboard/stats", Handler: admin.DashboardHandler(serverCtx)},

		// Permission
		{Method: http.MethodGet, Path: "/permission/tree", Handler: admin.PermissionTreeHandler(serverCtx)},
		{Method: http.MethodPost, Path: "/permission/create", Handler: admin.PermissionCreateHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/permission/:id", Handler: admin.PermissionUpdateHandler(serverCtx)},
		{Method: http.MethodDelete, Path: "/permission/:id", Handler: admin.PermissionDeleteHandler(serverCtx)},

		// Role
		{Method: http.MethodGet, Path: "/role/list", Handler: admin.RoleListHandler(serverCtx)},
		{Method: http.MethodGet, Path: "/role/:id", Handler: admin.RoleDetailHandler(serverCtx)},
		{Method: http.MethodPost, Path: "/role/create", Handler: admin.RoleCreateHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/role/:id", Handler: admin.RoleUpdateHandler(serverCtx)},
		{Method: http.MethodDelete, Path: "/role/:id", Handler: admin.RoleDeleteHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/role/:id/permissions", Handler: admin.RoleAssignPermissionHandler(serverCtx)},

		// Admin user
		{Method: http.MethodGet, Path: "/user/list", Handler: admin.AdminListHandler(serverCtx)},
		{Method: http.MethodGet, Path: "/user/:id", Handler: admin.AdminDetailHandler(serverCtx)},
		{Method: http.MethodPost, Path: "/user/create", Handler: admin.AdminCreateHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/user/:id", Handler: admin.AdminUpdateHandler(serverCtx)},
		{Method: http.MethodDelete, Path: "/user/:id", Handler: admin.AdminDeleteHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/user/:id/status", Handler: admin.AdminStatusHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/user/:id/roles", Handler: admin.AdminAssignRoleHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/user/:id/enable-agent", Handler: admin.AdminEnableAgentHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/user/:id/force-logout", Handler: admin.AdminForceLogoutHandler(serverCtx)},

		// Staff
		{Method: http.MethodGet, Path: "/staff/list", Handler: admin.StaffListHandler(serverCtx)},
		{Method: http.MethodGet, Path: "/staff/:id", Handler: admin.StaffDetailHandler(serverCtx)},
		{Method: http.MethodPost, Path: "/staff/create", Handler: admin.StaffCreateHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/staff/:id", Handler: admin.StaffUpdateHandler(serverCtx)},
		{Method: http.MethodDelete, Path: "/staff/:id", Handler: admin.StaffDeleteHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/staff/:id/status", Handler: admin.StaffStatusHandler(serverCtx)},

		// Config
		{Method: http.MethodGet, Path: "/config/list", Handler: admin.ConfigListHandler(serverCtx)},
		{Method: http.MethodPost, Path: "/config/create", Handler: admin.ConfigCreateHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/config/:id", Handler: admin.ConfigUpdateHandler(serverCtx)},
		{Method: http.MethodDelete, Path: "/config/:id", Handler: admin.ConfigDeleteHandler(serverCtx)},

		// Announcement
		{Method: http.MethodGet, Path: "/announcement/list", Handler: admin.AnnouncementListHandler(serverCtx)},
		{Method: http.MethodGet, Path: "/announcement/:id", Handler: admin.AnnouncementDetailHandler(serverCtx)},
		{Method: http.MethodPost, Path: "/announcement/create", Handler: admin.AnnouncementCreateHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/announcement/:id", Handler: admin.AnnouncementUpdateHandler(serverCtx)},
		{Method: http.MethodDelete, Path: "/announcement/:id", Handler: admin.AnnouncementDeleteHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/announcement/:id/publish", Handler: admin.AnnouncementPublishHandler(serverCtx)},

		// Tag
		{Method: http.MethodGet, Path: "/tag/list", Handler: admin.TagListHandler(serverCtx)},
		{Method: http.MethodPost, Path: "/tag/create", Handler: admin.TagCreateHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/tag/:id", Handler: admin.TagUpdateHandler(serverCtx)},
		{Method: http.MethodDelete, Path: "/tag/:id", Handler: admin.TagDeleteHandler(serverCtx)},

		// Quick reply category
		{Method: http.MethodGet, Path: "/quick-reply/category/tree", Handler: admin.QuickReplyCategoryTreeHandler(serverCtx)},
		{Method: http.MethodPost, Path: "/quick-reply/category/create", Handler: admin.QuickReplyCategoryCreateHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/quick-reply/category/:id", Handler: admin.QuickReplyCategoryUpdateHandler(serverCtx)},
		{Method: http.MethodDelete, Path: "/quick-reply/category/:id", Handler: admin.QuickReplyCategoryDeleteHandler(serverCtx)},

		// Quick reply
		{Method: http.MethodGet, Path: "/quick-reply/list", Handler: admin.QuickReplyListHandler(serverCtx)},
		{Method: http.MethodPost, Path: "/quick-reply/create", Handler: admin.QuickReplyCreateHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/quick-reply/:id", Handler: admin.QuickReplyUpdateHandler(serverCtx)},
		{Method: http.MethodDelete, Path: "/quick-reply/:id", Handler: admin.QuickReplyDeleteHandler(serverCtx)},

		// Work order
		{Method: http.MethodGet, Path: "/work-order/list", Handler: admin.WorkOrderListHandler(serverCtx)},
		{Method: http.MethodGet, Path: "/work-order/:id", Handler: admin.WorkOrderDetailHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/work-order/:id/assign", Handler: admin.WorkOrderAssignHandler(serverCtx)},
		{Method: http.MethodPut, Path: "/work-order/:id/close", Handler: admin.WorkOrderCloseHandler(serverCtx)},

		// Log
		{Method: http.MethodGet, Path: "/log/list", Handler: admin.LogListHandler(serverCtx)},
		{Method: http.MethodDelete, Path: "/log/:id", Handler: admin.LogDeleteHandler(serverCtx)},
		{Method: http.MethodPost, Path: "/log/batch-delete", Handler: admin.LogBatchDeleteHandler(serverCtx)},
	}

	server.AddRoutes(allRoutes, rest.WithPrefix("/api/v1/admin"))

	// Wrap all routes with auth middleware (skip public paths)
	skipPaths := map[string]bool{
		"/api/v1/admin/login": true,
	}
	server.Use(func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if skipPaths[r.URL.Path] {
				next(w, r)
				return
			}
			// Only apply auth for admin routes
			if strings.HasPrefix(r.URL.Path, "/api/v1/admin") {
				auth.Handle(next)(w, r)
				return
			}
			next(w, r)
		}
	})
}
