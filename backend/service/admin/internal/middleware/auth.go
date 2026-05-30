package middleware

import (
	"context"
	"errors"
	"github.com/goccy/go-json"
	"github.com/golang-jwt/jwt/v4"
	"net/http"
	"strings"
)

const (
	AdminIdKey = "admin_id"
	AccountKey = "account"
)

var (
	ErrTokenInvalid = errors.New("token invalid")
	ErrTokenExpired = errors.New("token expired")
	ErrTokenVersion = errors.New("token version mismatch")
	ErrTokenMissing = errors.New("token missing")
)

type JWTClaims struct {
	AdminId      int64  `json:"admin_id"`
	Account      string `json:"account"`
	TokenVersion int    `json:"token_version"`
	jwt.RegisteredClaims
}

type AuthMiddleware struct {
	Secret       string
	CheckVersion func(ctx context.Context, adminId int64, tokenVersion int) bool
}

func NewAuthMiddleware(secret string, checkVersion func(ctx context.Context, adminId int64, tokenVersion int) bool) *AuthMiddleware {
	return &AuthMiddleware{
		Secret:       secret,
		CheckVersion: checkVersion,
	}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeJSON(w, 401, "未登录，请先登录")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			writeJSON(w, 401, "认证格式错误")
			return
		}

		token, err := jwt.ParseWithClaims(parts[1], &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
			return []byte(m.Secret), nil
		})
		if err != nil || !token.Valid {
			writeJSON(w, 401, "Token 无效或已过期，请重新登录")
			return
		}

		claims, ok := token.Claims.(*JWTClaims)
		if !ok {
			writeJSON(w, 401, "Token 解析失败")
			return
		}

		if m.CheckVersion != nil && !m.CheckVersion(r.Context(), claims.AdminId, claims.TokenVersion) {
			writeJSON(w, 401, "账号已被强制下线，请重新登录")
			return
		}

		ctx := context.WithValue(r.Context(), AdminIdKey, claims.AdminId)
		ctx = context.WithValue(ctx, AccountKey, claims.Account)
		next(w, r.WithContext(ctx))
	}
}

func writeJSON(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code": code,
		"msg":  msg,
	})
}
