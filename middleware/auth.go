package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"patent-api/api/service"
	"patent-api/internal/model"
)

// AuthMiddleware 认证中间件
type AuthMiddleware struct {
	authService *service.AuthService
}

// NewAuthMiddleware 创建认证中间件实例
func NewAuthMiddleware(authService *service.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}

// RequireAuth 需要认证的中间件
func (m *AuthMiddleware) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 获取令牌
		token := m.getTokenFromHeader(r)
		if token == "" {
			m.writeErrorResponse(w, http.StatusUnauthorized, "缺少认证令牌")
			return
		}

		// 验证令牌
		user, err := m.authService.ValidateToken(token)
		if err != nil {
			m.writeErrorResponse(w, http.StatusUnauthorized, "无效的认证令牌")
			return
		}

		// 将用户信息添加到请求上下文
		r.Header.Set("X-User-ID", fmt.Sprintf("%d", user.ID))
		r.Header.Set("X-User-Role", string(user.Role))
		r.Header.Set("X-User-Username", user.Username)

		next(w, r)
	}
}

// RequireAdmin 需要管理员权限的中间件
func (m *AuthMiddleware) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 获取令牌
		token := m.getTokenFromHeader(r)
		if token == "" {
			m.writeErrorResponse(w, http.StatusUnauthorized, "缺少认证令牌")
			return
		}

		// 验证令牌
		user, err := m.authService.ValidateToken(token)
		if err != nil {
			m.writeErrorResponse(w, http.StatusUnauthorized, "无效的认证令牌")
			return
		}

		// 检查管理员权限
		if user.Role != model.RoleAdmin {
			m.writeErrorResponse(w, http.StatusForbidden, "需要管理员权限")
			return
		}

		// 将用户信息添加到请求上下文
		r.Header.Set("X-User-ID", fmt.Sprintf("%d", user.ID))
		r.Header.Set("X-User-Role", string(user.Role))
		r.Header.Set("X-User-Username", user.Username)

		next(w, r)
	}
}

// OptionalAuth 可选认证的中间件（不强制要求登录）
func (m *AuthMiddleware) OptionalAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 获取令牌
		token := m.getTokenFromHeader(r)
		if token != "" {
			// 如果有令牌，尝试验证
			user, err := m.authService.ValidateToken(token)
			if err == nil {
				// 验证成功，添加用户信息到请求上下文
				r.Header.Set("X-User-ID", fmt.Sprintf("%d", user.ID))
				r.Header.Set("X-User-Role", string(user.Role))
				r.Header.Set("X-User-Username", user.Username)
			}
		}

		next(w, r)
	}
}

// getTokenFromHeader 从请求头获取令牌
func (m *AuthMiddleware) getTokenFromHeader(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}

	// 支持 "Bearer token" 格式
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) == 2 && parts[0] == "Bearer" {
		return parts[1]
	}

	// 也支持直接传递令牌
	return authHeader
}

// writeErrorResponse 写入错误响应
func (m *AuthMiddleware) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write([]byte(fmt.Sprintf(`{"success":false,"message":"%s","data":null}`, message)))
}
