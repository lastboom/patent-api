package controller

import (
	"fmt"
	"net/http"
	"strings"

	"patent-api/api/service"
	"patent-api/internal/model"
)

// AuthController 认证控制器
type AuthController struct {
	BaseController
	authService *service.AuthService
}

// NewAuthController 创建认证控制器实例
func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

// Login 用户登录
func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req service.LoginRequest
	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需字段
	if err := c.ValidateRequired(map[string]interface{}{
		"username": req.Username,
		"password": req.Password,
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 获取客户端信息
	ipAddress := c.getClientIP(r)
	userAgent := r.Header.Get("User-Agent")

	// 执行登录
	response, err := c.authService.Login(&req, ipAddress, userAgent)
	if err != nil {
		c.HandleError(w, err, "登录失败")
		return
	}

	c.HandleSuccessWithMessage(w, "登录成功", response)
}

// Logout 用户登出
func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 从请求头获取令牌
	token := c.getTokenFromHeader(r)
	if token == "" {
		c.HandleValidationError(w, fmt.Errorf("缺少认证令牌"))
		return
	}

	// 执行登出
	err := c.authService.Logout(token)
	if err != nil {
		c.HandleError(w, err, "登出失败")
		return
	}

	c.HandleSuccessWithMessage(w, "登出成功", nil)
}

// GetCurrentUser 获取当前用户信息
func (c *AuthController) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 从请求头获取令牌
	token := c.getTokenFromHeader(r)
	if token == "" {
		c.HandleValidationError(w, fmt.Errorf("缺少认证令牌"))
		return
	}

	// 验证令牌并获取用户信息
	user, err := c.authService.ValidateToken(token)
	if err != nil {
		c.HandleError(w, err, "获取用户信息失败")
		return
	}

	c.HandleSuccess(w, user)
}

// RefreshToken 刷新令牌
func (c *AuthController) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 从请求头获取令牌
	token := c.getTokenFromHeader(r)
	if token == "" {
		c.HandleValidationError(w, fmt.Errorf("缺少认证令牌"))
		return
	}

	// 刷新令牌
	response, err := c.authService.RefreshToken(token)
	if err != nil {
		c.HandleError(w, err, "刷新令牌失败")
		return
	}

	c.HandleSuccessWithMessage(w, "令牌刷新成功", response)
}

// ChangePassword 修改密码
func (c *AuthController) ChangePassword(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 获取当前用户
	user, err := c.getCurrentUser(r)
	if err != nil {
		c.HandleError(w, err, "获取用户信息失败")
		return
	}

	var req service.ChangePasswordRequest
	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需字段
	if err := c.ValidateRequired(map[string]interface{}{
		"old_password": req.OldPassword,
		"new_password": req.NewPassword,
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 修改密码
	err = c.authService.ChangePassword(user.ID, &req)
	if err != nil {
		c.HandleError(w, err, "修改密码失败")
		return
	}

	c.HandleSuccessWithMessage(w, "密码修改成功", nil)
}

// getTokenFromHeader 从请求头获取令牌
func (c *AuthController) getTokenFromHeader(r *http.Request) string {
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

// getClientIP 获取客户端IP地址
func (c *AuthController) getClientIP(r *http.Request) string {
	// 检查 X-Forwarded-For 头
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return strings.Split(forwarded, ",")[0]
	}

	// 检查 X-Real-IP 头
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// 使用 RemoteAddr
	return strings.Split(r.RemoteAddr, ":")[0]
}

// getCurrentUser 获取当前用户（内部使用）
func (c *AuthController) getCurrentUser(r *http.Request) (*model.User, error) {
	token := c.getTokenFromHeader(r)
	if token == "" {
		return nil, fmt.Errorf("缺少认证令牌")
	}

	return c.authService.ValidateToken(token)
}
