package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"patent-api/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthService 认证服务
type AuthService struct {
	db *gorm.DB
}

// NewAuthService 创建认证服务实例
func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{db: db}
}

// LoginRequest 登录请求结构
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Remember bool   `json:"remember"`
}

// LoginResponse 登录响应结构
type LoginResponse struct {
	Token       string      `json:"token"`
	User        *model.User `json:"user"`
	ExpiresAt   time.Time   `json:"expires_at"`
	Permissions []string    `json:"permissions"`
}

// RegisterRequest 注册请求结构
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	RealName string `json:"real_name"`
	Phone    string `json:"phone"`
}

// ChangePasswordRequest 修改密码请求结构
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// Login 用户登录
func (s *AuthService) Login(req *LoginRequest, ipAddress, userAgent string) (*LoginResponse, error) {
	// 查找用户
	var user model.User
	err := s.db.Where("username = ? OR email = ?", req.Username, req.Username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.logLoginAttempt(0, req.Username, ipAddress, userAgent, false, "用户不存在")
			return nil, errors.New("用户名或密码错误")
		}
		return nil, err
	}

	// 检查用户状态
	if user.Status != model.StatusActive {
		s.logLoginAttempt(user.ID, req.Username, ipAddress, userAgent, false, "用户已被禁用")
		return nil, errors.New("用户账号已被禁用")
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		s.logLoginAttempt(user.ID, req.Username, ipAddress, userAgent, false, "密码错误")
		return nil, errors.New("用户名或密码错误")
	}

	// 生成会话令牌
	token, err := s.generateToken()
	if err != nil {
		return nil, err
	}

	// 设置过期时间
	var expiresAt time.Time
	if req.Remember {
		expiresAt = time.Now().Add(30 * 24 * time.Hour) // 30天
	} else {
		expiresAt = time.Now().Add(24 * time.Hour) // 1天
	}

	// 创建会话
	session := model.UserSession{
		UserID:    user.ID,
		Token:     token,
		ExpiresAt: expiresAt,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		IsActive:  true,
	}

	err = s.db.Create(&session).Error
	if err != nil {
		return nil, err
	}

	// 更新用户最后登录信息
	now := time.Now()
	user.LastLoginAt = &now
	user.LastLoginIP = ipAddress
	s.db.Save(&user)

	// 记录登录日志
	s.logLoginAttempt(user.ID, req.Username, ipAddress, userAgent, true, "")

	// 获取用户权限
	permissions, err := s.GetUserPermissions(user.ID)
	if err != nil {
		permissions = []string{} // 如果获取权限失败，返回空权限列表
	}

	// 清除密码字段
	user.Password = ""

	return &LoginResponse{
		Token:       token,
		User:        &user,
		ExpiresAt:   expiresAt,
		Permissions: permissions,
	}, nil
}

// Logout 用户登出
func (s *AuthService) Logout(token string) error {
	return s.db.Model(&model.UserSession{}).
		Where("token = ?", token).
		Update("is_active", false).Error
}

// ValidateToken 验证令牌
func (s *AuthService) ValidateToken(token string) (*model.User, error) {
	var session model.UserSession
	err := s.db.Preload("User").
		Where("token = ? AND is_active = ? AND expires_at > ?", token, true, time.Now()).
		First(&session).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("无效的令牌")
		}
		return nil, err
	}

	// 检查用户状态
	if session.User.Status != model.StatusActive {
		return nil, errors.New("用户账号已被禁用")
	}

	// 清除密码字段
	session.User.Password = ""

	return &session.User, nil
}

// Register 用户注册（仅管理员可用）
func (s *AuthService) Register(req *RegisterRequest) (*model.User, error) {
	// 检查用户名是否已存在
	var count int64
	s.db.Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	s.db.Model(&model.User{}).Where("email = ?", req.Email).Count(&count)
	if count > 0 {
		return nil, errors.New("邮箱已存在")
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 创建用户
	user := model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		RealName: req.RealName,
		Phone:    req.Phone,
		Role:     model.RoleUser, // 默认为普通管理员
		Status:   model.StatusActive,
	}

	err = s.db.Create(&user).Error
	if err != nil {
		return nil, err
	}

	// 清除密码字段
	user.Password = ""

	return &user, nil
}

// ChangePassword 修改密码
func (s *AuthService) ChangePassword(userID uint, req *ChangePasswordRequest) error {
	// 获取用户
	var user model.User
	err := s.db.First(&user, userID).Error
	if err != nil {
		return err
	}

	// 验证旧密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword))
	if err != nil {
		return errors.New("原密码错误")
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 更新密码
	return s.db.Model(&user).Update("password", string(hashedPassword)).Error
}

// GetUserPermissions 获取用户权限
func (s *AuthService) GetUserPermissions(userID uint) ([]string, error) {
	var user model.User
	err := s.db.First(&user, userID).Error
	if err != nil {
		return nil, err
	}

	var permissions []string
	err = s.db.Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role = ?", user.Role).
		Pluck("permissions.code", &permissions).Error

	return permissions, err
}

// RefreshToken 刷新令牌
func (s *AuthService) RefreshToken(oldToken string) (*LoginResponse, error) {
	// 查找现有会话
	var session model.UserSession
	err := s.db.Preload("User").
		Where("token = ? AND is_active = ?", oldToken, true).
		First(&session).Error

	if err != nil {
		return nil, errors.New("无效的令牌")
	}

	// 检查是否即将过期（1小时内）
	if time.Until(session.ExpiresAt) > time.Hour {
		return nil, errors.New("令牌尚未到期")
	}

	// 生成新令牌
	newToken, err := s.generateToken()
	if err != nil {
		return nil, err
	}

	// 更新会话
	session.Token = newToken
	session.ExpiresAt = time.Now().Add(24 * time.Hour)
	err = s.db.Save(&session).Error
	if err != nil {
		return nil, err
	}

	// 获取用户权限
	permissions, err := s.GetUserPermissions(session.User.ID)
	if err != nil {
		permissions = []string{}
	}

	// 清除密码字段
	session.User.Password = ""

	return &LoginResponse{
		Token:       newToken,
		User:        &session.User,
		ExpiresAt:   session.ExpiresAt,
		Permissions: permissions,
	}, nil
}

// CleanupExpiredSessions 清理过期会话
func (s *AuthService) CleanupExpiredSessions() error {
	return s.db.Where("expires_at < ?", time.Now()).Delete(&model.UserSession{}).Error
}

// generateToken 生成随机令牌
func (s *AuthService) generateToken() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// logLoginAttempt 记录登录尝试
func (s *AuthService) logLoginAttempt(userID uint, username, ipAddress, userAgent string, success bool, failReason string) {
	log := model.UserLoginLog{
		UserID:     userID,
		Username:   username,
		IPAddress:  ipAddress,
		UserAgent:  userAgent,
		LoginTime:  time.Now(),
		Success:    success,
		FailReason: failReason,
	}
	s.db.Create(&log)
}

// GetCurrentUser 获取当前用户信息
func (s *AuthService) GetCurrentUser(userID uint) (*model.User, error) {
	var user model.User
	err := s.db.First(&user, userID).Error
	if err != nil {
		return nil, err
	}

	// 清除密码字段
	user.Password = ""

	return &user, nil
}

// InitializeDefaultAdmin 初始化默认管理员账户
func (s *AuthService) InitializeDefaultAdmin() error {
	// 检查是否已有管理员账户
	var count int64
	s.db.Model(&model.User{}).Where("role = ?", model.RoleAdmin).Count(&count)
	if count > 0 {
		return nil // 已有管理员，不需要创建
	}

	// 创建默认管理员账户
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := model.User{
		Username: "admin",
		Email:    "admin@patent.com",
		Password: string(hashedPassword),
		RealName: "系统管理员",
		Role:     model.RoleAdmin,
		Status:   model.StatusActive,
	}

	return s.db.Create(&admin).Error
}

// GetUsers 获取用户列表（仅管理员）
func (s *AuthService) GetUsers(page, pageSize int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	// 获取总数
	s.db.Model(&model.User{}).Count(&total)

	// 分页查询
	offset := (page - 1) * pageSize
	err := s.db.Select("id, username, email, real_name, phone, role, status, last_login_at, last_login_ip, created_at, updated_at").
		Offset(offset).
		Limit(pageSize).
		Order("created_at DESC").
		Find(&users).Error

	return users, total, err
}

// UpdateUserStatus 更新用户状态（仅管理员）
func (s *AuthService) UpdateUserStatus(userID uint, status model.UserStatus) error {
	return s.db.Model(&model.User{}).Where("id = ?", userID).Update("status", status).Error
}

// DeleteUser 删除用户（仅管理员）
func (s *AuthService) DeleteUser(userID uint) error {
	// 删除用户相关的会话和日志
	s.db.Where("user_id = ?", userID).Delete(&model.UserSession{})
	s.db.Where("user_id = ?", userID).Delete(&model.UserLoginLog{})

	// 删除用户
	return s.db.Delete(&model.User{}, userID).Error
}

// ResetUserPassword 重置用户密码（仅管理员）
func (s *AuthService) ResetUserPassword(userID uint, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.db.Model(&model.User{}).Where("id = ?", userID).Update("password", string(hashedPassword)).Error
}
