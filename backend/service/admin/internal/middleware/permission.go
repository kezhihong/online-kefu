package middleware

import (
	"context"
	"net/http"
	"strings"
)

type PermissionMiddleware struct {
	GetPerms func(ctx context.Context, adminId int64) ([]string, error)
}

func NewPermissionMiddleware(getPerms func(ctx context.Context, adminId int64) ([]string, error)) *PermissionMiddleware {
	return &PermissionMiddleware{GetPerms: getPerms}
}

// routeToPerm maps API path patterns to required permission codes.
// Paths not listed here are considered public (dashboard, login, etc.).
var routeToPerm = map[string]string{
	// Permission / Menu management
	"GET /api/v1/admin/permission/tree":   "system:menu",
	"POST /api/v1/admin/permission/create": "system:menu:create",
	"PUT /api/v1/admin/permission/":        "system:menu:update",
	"DELETE /api/v1/admin/permission/":     "system:menu:delete",

	// Role management
	"GET /api/v1/admin/role/list":          "system:role",
	"GET /api/v1/admin/role/":              "system:role",
	"POST /api/v1/admin/role/create":       "system:role:create",
	"PUT /api/v1/admin/role/":              "system:role:update",
	"DELETE /api/v1/admin/role/":           "system:role:delete",

	// Admin management
	"GET /api/v1/admin/user/list":          "system:admin",
	"GET /api/v1/admin/user/":             "system:admin",
	"POST /api/v1/admin/user/create":      "system:admin:create",
	"PUT /api/v1/admin/user/":             "system:admin:update",
	"DELETE /api/v1/admin/user/":          "system:admin:delete",

	// Staff management
	"GET /api/v1/admin/staff/list":         "agent:list",
	"GET /api/v1/admin/staff/":            "agent:list",
	"POST /api/v1/admin/staff/create":     "agent:create",
	"PUT /api/v1/admin/staff/":            "agent:update",
	"DELETE /api/v1/admin/staff/":         "agent:delete",

	// System config
	"GET /api/v1/admin/config/list":        "system:config",
	"POST /api/v1/admin/config/create":     "system:config:create",
	"PUT /api/v1/admin/config/":            "system:config:update",
	"DELETE /api/v1/admin/config/":         "system:config:delete",

	// Announcement
	"GET /api/v1/admin/announcement/list":  "content:announce",
	"GET /api/v1/admin/announcement/":     "content:announce",
	"POST /api/v1/admin/announcement/create": "content:announce:create",
	"PUT /api/v1/admin/announcement/":      "content:announce:update",
	"DELETE /api/v1/admin/announcement/":   "content:announce:delete",

	// Tag
	"GET /api/v1/admin/tag/list":           "content:tag",
	"POST /api/v1/admin/tag/create":       "content:tag:create",
	"PUT /api/v1/admin/tag/":              "content:tag:update",
	"DELETE /api/v1/admin/tag/":           "content:tag:delete",

	// Quick reply
	"GET /api/v1/admin/quick-reply/category/tree": "content:quick-reply",
	"POST /api/v1/admin/quick-reply/category/create": "content:quick-reply:create",
	"PUT /api/v1/admin/quick-reply/category/":    "content:quick-reply:update",
	"DELETE /api/v1/admin/quick-reply/category/": "content:quick-reply:delete",
	"GET /api/v1/admin/quick-reply/list":         "content:quick-reply",
	"POST /api/v1/admin/quick-reply/create":      "content:quick-reply:create",
	"PUT /api/v1/admin/quick-reply/":             "content:quick-reply:update",
	"DELETE /api/v1/admin/quick-reply/":          "content:quick-reply:delete",

	// Work order
	"GET /api/v1/admin/work-order/list":   "work-order:list",
	"GET /api/v1/admin/work-order/":      "work-order:list",
	"PUT /api/v1/admin/work-order/":      "work-order:assign",
	"DELETE /api/v1/admin/log/":           "system:log",

	// Log
	"GET /api/v1/admin/log/list":          "system:log",
}

func (m *PermissionMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		adminId, ok := r.Context().Value(AdminIdKey).(int64)
		if !ok || adminId == 0 {
			next(w, r)
			return
		}

		// Match route to permission code
		permCode, required := matchRoute(r.Method, r.URL.Path)
		if !required {
			next(w, r)
			return
		}

		perms, err := m.GetPerms(r.Context(), adminId)
		if err != nil {
			writeJSON(w, 500, "权限查询失败")
			return
		}

		// Super admin has all permissions
		for _, p := range perms {
			if p == "*" || p == permCode {
				next(w, r)
				return
			}
		}
		writeJSON(w, 403, "无权限访问")
	}
}

func matchRoute(method, path string) (string, bool) {
	// Exact match first
	if code, ok := routeToPerm[method+" "+path]; ok {
		return code, true
	}
	// Prefix match (for paths with IDs like /role/123)
	for key, code := range routeToPerm {
		if strings.HasPrefix(key, method+" ") {
			keyPath := key[len(method)+1:]
			if strings.HasPrefix(path, keyPath) && len(path) > len(keyPath) {
				return code, true
			}
		}
	}
	return "", false
}
