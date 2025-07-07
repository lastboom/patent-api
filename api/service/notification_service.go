package service

import (
	"encoding/json"
	"fmt"
	"log"
	"patent-api/api/dao"
	"patent-api/internal/model"
	"strings"
	"time"

	"gorm.io/gorm"
)

// NotificationService 通知服务
type NotificationService struct {
	db                    *gorm.DB
	notificationDAO       *dao.NotificationDAO
	templateDAO           *dao.TemplateDAO
	configDAO             *dao.ConfigDAO
	emailService          EmailService
	smsService            SMSService
	wechatService         WechatService
	systemNotificationDAO *dao.SystemNotificationDAO
}

// NewNotificationService 创建通知服务实例
func NewNotificationService(db *gorm.DB) *NotificationService {
	return &NotificationService{
		db:                    db,
		notificationDAO:       dao.NewNotificationDAO(db),
		templateDAO:           dao.NewTemplateDAO(db),
		configDAO:             dao.NewConfigDAO(db),
		emailService:          NewEmailService(),
		smsService:            NewSMSService(),
		wechatService:         NewWechatService(),
		systemNotificationDAO: dao.NewSystemNotificationDAO(db),
	}
}

// CreateNotificationRequest 创建通知请求
type CreateNotificationRequest struct {
	SHENQINGBH    string                     `json:"shenqingbh" binding:"required"`
	FeeRecordID   uint                       `json:"fee_record_id"`
	Type          model.NotificationType     `json:"type" binding:"required"`
	Priority      model.NotificationPriority `json:"priority"`
	Recipient     string                     `json:"recipient" binding:"required"`
	Subject       string                     `json:"subject"`
	Content       string                     `json:"content" binding:"required"`
	ScheduledTime *time.Time                 `json:"scheduled_time"`
	TemplateCode  string                     `json:"template_code"`
	TemplateVars  map[string]interface{}     `json:"template_vars"`
	Metadata      map[string]interface{}     `json:"metadata"`
}

// BatchNotificationRequest 批量通知请求
type BatchNotificationRequest struct {
	BatchID       string                      `json:"batch_id"`
	Notifications []CreateNotificationRequest `json:"notifications" binding:"required"`
	Priority      model.NotificationPriority  `json:"priority"`
	ScheduledTime *time.Time                  `json:"scheduled_time"`
}

// NotificationListRequest 通知列表请求
type NotificationListRequest struct {
	Page       int                        `json:"page"`
	PageSize   int                        `json:"page_size"`
	SHENQINGBH string                     `json:"shenqingbh"`
	Type       model.NotificationType     `json:"type"`
	Status     model.NotificationStatus   `json:"status"`
	Priority   model.NotificationPriority `json:"priority"`
	StartDate  *time.Time                 `json:"start_date"`
	EndDate    *time.Time                 `json:"end_date"`
	Recipient  string                     `json:"recipient"`
	BatchID    string                     `json:"batch_id"`
}

// NotificationStatsResponse 通知统计响应
type NotificationStatsResponse struct {
	TotalSent     int                                `json:"total_sent"`
	TotalSuccess  int                                `json:"total_success"`
	TotalFailed   int                                `json:"total_failed"`
	TotalPending  int                                `json:"total_pending"`
	SuccessRate   float64                            `json:"success_rate"`
	ByType        map[model.NotificationType]int     `json:"by_type"`
	ByStatus      map[model.NotificationStatus]int   `json:"by_status"`
	ByPriority    map[model.NotificationPriority]int `json:"by_priority"`
	Recent24Hours int                                `json:"recent_24_hours"`
	RecentWeek    int                                `json:"recent_week"`
}

// CreateNotification 创建单个通知
func (s *NotificationService) CreateNotification(req *CreateNotificationRequest) (*model.NotificationRecord, error) {
	// 验证通知类型配置
	config, err := s.configDAO.GetConfigByType(req.Type)
	if err != nil {
		return nil, fmt.Errorf("获取通知配置失败: %v", err)
	}
	if !config.IsActive {
		return nil, fmt.Errorf("通知类型 %s 未启用", req.Type)
	}

	// 处理模板
	var subject, content string
	if req.TemplateCode != "" {
		template, err := s.templateDAO.GetTemplateByCode(req.TemplateCode)
		if err != nil {
			return nil, fmt.Errorf("获取通知模板失败: %v", err)
		}

		subject, content, err = s.renderTemplate(template, req.TemplateVars)
		if err != nil {
			return nil, fmt.Errorf("渲染模板失败: %v", err)
		}
	} else {
		subject = req.Subject
		content = req.Content
	}

	// 设置默认值
	if req.Priority == "" {
		req.Priority = model.NotificationPriorityNormal
	}

	scheduledTime := time.Now()
	if req.ScheduledTime != nil {
		scheduledTime = *req.ScheduledTime
	}

	// 序列化元数据
	metadataJSON := ""
	if req.Metadata != nil {
		if data, err := json.Marshal(req.Metadata); err == nil {
			metadataJSON = string(data)
		}
	}

	// 创建通知记录
	notification := &model.NotificationRecord{
		SHENQINGBH:    req.SHENQINGBH,
		FeeRecordID:   req.FeeRecordID,
		Type:          req.Type,
		Priority:      req.Priority,
		Recipient:     req.Recipient,
		Subject:       subject,
		Content:       content,
		Status:        model.NotificationStatusPending,
		ScheduledTime: scheduledTime,
		Metadata:      metadataJSON,
	}

	if err := s.notificationDAO.CreateNotification(notification); err != nil {
		return nil, fmt.Errorf("创建通知记录失败: %v", err)
	}

	// 添加到队列
	if err := s.addToQueue(notification); err != nil {
		log.Printf("添加通知到队列失败: %v", err)
	}

	return notification, nil
}

// CreateBatchNotification 创建批量通知
func (s *NotificationService) CreateBatchNotification(req *BatchNotificationRequest) ([]model.NotificationRecord, error) {
	if len(req.Notifications) == 0 {
		return nil, fmt.Errorf("通知列表不能为空")
	}

	// 生成批次ID
	batchID := req.BatchID
	if batchID == "" {
		batchID = fmt.Sprintf("batch_%d", time.Now().Unix())
	}

	var notifications []model.NotificationRecord

	// 开启事务
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, notifyReq := range req.Notifications {
		// 应用批量设置
		if req.Priority != "" {
			notifyReq.Priority = req.Priority
		}
		if req.ScheduledTime != nil {
			notifyReq.ScheduledTime = req.ScheduledTime
		}

		// 创建通知
		notification, err := s.CreateNotification(&notifyReq)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("创建通知失败: %v", err)
		}

		// 更新批次ID
		notification.BatchID = batchID
		if err := tx.Save(notification).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("更新批次ID失败: %v", err)
		}

		notifications = append(notifications, *notification)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("提交事务失败: %v", err)
	}

	log.Printf("批量创建通知成功，批次ID: %s, 数量: %d", batchID, len(notifications))
	return notifications, nil
}

// SendNotification 发送通知
func (s *NotificationService) SendNotification(notificationID uint) error {
	notification, err := s.notificationDAO.GetNotificationByID(notificationID)
	if err != nil {
		return fmt.Errorf("获取通知记录失败: %v", err)
	}

	if notification.Status != model.NotificationStatusPending {
		return fmt.Errorf("通知状态不是待发送: %s", notification.Status)
	}

	// 根据通知类型发送
	var sendErr error
	switch notification.Type {
	case model.NotificationTypeEmail:
		sendErr = s.sendEmail(notification)
	case model.NotificationTypeSMS:
		sendErr = s.sendSMS(notification)
	case model.NotificationTypeWechat:
		sendErr = s.sendWechat(notification)
	case model.NotificationTypeSystem:
		sendErr = s.sendSystemNotification(notification)
	case model.NotificationTypeWebhook:
		sendErr = s.sendWebhook(notification)
	default:
		sendErr = fmt.Errorf("不支持的通知类型: %s", notification.Type)
	}

	// 更新发送状态
	now := time.Now()
	if sendErr != nil {
		notification.Status = model.NotificationStatusFailed
		notification.ErrorMessage = sendErr.Error()
		notification.RetryCount++
	} else {
		notification.Status = model.NotificationStatusSent
		notification.SentTime = &now
	}

	if err := s.notificationDAO.UpdateNotification(notification); err != nil {
		log.Printf("更新通知状态失败: %v", err)
	}

	return sendErr
}

// GetNotificationList 获取通知列表
func (s *NotificationService) GetNotificationList(req *NotificationListRequest) (*dao.NotificationListResult, error) {
	query := &dao.NotificationListQuery{
		Page:       req.Page,
		PageSize:   req.PageSize,
		SHENQINGBH: req.SHENQINGBH,
		Type:       string(req.Type),
		Status:     string(req.Status),
		Priority:   string(req.Priority),
		StartDate:  req.StartDate,
		EndDate:    req.EndDate,
		Recipient:  req.Recipient,
		BatchID:    req.BatchID,
	}

	return s.notificationDAO.GetNotificationList(query)
}

// GetNotificationStats 获取通知统计
func (s *NotificationService) GetNotificationStats() (*NotificationStatsResponse, error) {
	stats, err := s.notificationDAO.GetNotificationStats()
	if err != nil {
		return nil, err
	}

	return &NotificationStatsResponse{
		TotalSent:     stats.TotalSent,
		TotalSuccess:  stats.TotalSuccess,
		TotalFailed:   stats.TotalFailed,
		TotalPending:  stats.TotalPending,
		SuccessRate:   stats.SuccessRate,
		ByType:        stats.ByType,
		ByStatus:      stats.ByStatus,
		ByPriority:    stats.ByPriority,
		Recent24Hours: stats.Recent24Hours,
		RecentWeek:    stats.RecentWeek,
	}, nil
}

// ProcessQueue 处理通知队列
func (s *NotificationService) ProcessQueue() error {
	// 获取待处理的通知
	pendingNotifications, err := s.notificationDAO.GetPendingNotifications()
	if err != nil {
		return fmt.Errorf("获取待处理通知失败: %v", err)
	}

	log.Printf("开始处理通知队列，待处理数量: %d", len(pendingNotifications))

	for _, notification := range pendingNotifications {
		// 检查是否到达发送时间
		if time.Now().Before(notification.ScheduledTime) {
			continue
		}

		// 发送通知
		if err := s.SendNotification(notification.ID); err != nil {
			log.Printf("发送通知失败 [ID:%d]: %v", notification.ID, err)

			// 检查是否需要重试
			config, _ := s.configDAO.GetConfigByType(notification.Type)
			if config != nil && notification.RetryCount < config.MaxRetries {
				// 计算下次重试时间
				nextRetryTime := time.Now().Add(time.Duration(config.RetryInterval) * time.Minute)
				s.notificationDAO.UpdateRetryTime(notification.ID, nextRetryTime)
			}
		} else {
			log.Printf("通知发送成功 [ID:%d]", notification.ID)
		}
	}

	return nil
}

// CreateFeeReminder 创建缴费提醒（兼容原有接口）
func (s *NotificationService) CreateFeeReminder(shenqingbh string, feeRecordID uint, reminderType string, reminderDate time.Time, content string) error {
	// 转换为新的通知系统
	notificationType := s.convertReminderTypeToNotificationType(reminderType)

	// 获取收件人信息
	recipient, err := s.getRecipientByShenqingbh(shenqingbh, notificationType)
	if err != nil {
		return fmt.Errorf("获取收件人信息失败: %v", err)
	}

	req := &CreateNotificationRequest{
		SHENQINGBH:    shenqingbh,
		FeeRecordID:   feeRecordID,
		Type:          notificationType,
		Priority:      model.NotificationPriorityNormal,
		Recipient:     recipient,
		Subject:       "专利缴费提醒",
		Content:       content,
		ScheduledTime: &reminderDate,
	}

	_, err = s.CreateNotification(req)
	return err
}

// 私有方法

// renderTemplate 渲染模板
func (s *NotificationService) renderTemplate(template *model.NotificationTemplate, vars map[string]interface{}) (string, string, error) {
	subject := template.Subject
	content := template.Content

	// 简单的变量替换
	for key, value := range vars {
		placeholder := fmt.Sprintf("{{%s}}", key)
		valueStr := fmt.Sprintf("%v", value)
		subject = strings.ReplaceAll(subject, placeholder, valueStr)
		content = strings.ReplaceAll(content, placeholder, valueStr)
	}

	return subject, content, nil
}

// addToQueue 添加到队列
func (s *NotificationService) addToQueue(notification *model.NotificationRecord) error {
	queue := &model.NotificationQueue{
		RecordID:      notification.ID,
		Type:          notification.Type,
		Priority:      notification.Priority,
		Status:        "queued",
		ScheduledTime: notification.ScheduledTime,
	}

	return s.db.Create(queue).Error
}

// sendEmail 发送邮件
func (s *NotificationService) sendEmail(notification *model.NotificationRecord) error {
	return s.emailService.SendEmail(notification.Recipient, notification.Subject, notification.Content)
}

// sendSMS 发送短信
func (s *NotificationService) sendSMS(notification *model.NotificationRecord) error {
	return s.smsService.SendSMS(notification.Recipient, notification.Content)
}

// sendWechat 发送微信
func (s *NotificationService) sendWechat(notification *model.NotificationRecord) error {
	return s.wechatService.SendMessage(notification.Recipient, notification.Subject, notification.Content)
}

// sendSystemNotification 发送系统通知
func (s *NotificationService) sendSystemNotification(notification *model.NotificationRecord) error {
	return s.systemNotificationDAO.CreateSystemNotification(notification)
}

// sendWebhook 发送Webhook
func (s *NotificationService) sendWebhook(notification *model.NotificationRecord) error {
	// 实现Webhook发送逻辑
	return fmt.Errorf("Webhook功能待实现")
}

// convertReminderTypeToNotificationType 转换提醒类型
func (s *NotificationService) convertReminderTypeToNotificationType(reminderType string) model.NotificationType {
	switch reminderType {
	case "email":
		return model.NotificationTypeEmail
	case "sms":
		return model.NotificationTypeSMS
	case "wechat":
		return model.NotificationTypeWechat
	case "system":
		return model.NotificationTypeSystem
	default:
		return model.NotificationTypeSystem
	}
}

// getRecipientByShenqingbh 根据申请号获取收件人
func (s *NotificationService) getRecipientByShenqingbh(shenqingbh string, notificationType model.NotificationType) (string, error) {
	// 这里应该从客户或代理人表中获取联系方式
	// 暂时返回默认值
	switch notificationType {
	case model.NotificationTypeEmail:
		return "example@example.com", nil
	case model.NotificationTypeSMS:
		return "13800138000", nil
	case model.NotificationTypeWechat:
		return "wechat_openid", nil
	default:
		return "system", nil
	}
}

// 外部服务接口定义

// EmailService 邮件服务接口
type EmailService interface {
	SendEmail(to, subject, content string) error
}

// SMSService 短信服务接口
type SMSService interface {
	SendSMS(to, content string) error
}

// WechatService 微信服务接口
type WechatService interface {
	SendMessage(openID, title, content string) error
}

// 简单实现（实际项目中应该使用真实的服务提供商）

type emailService struct{}

func NewEmailService() EmailService {
	return &emailService{}
}

func (e *emailService) SendEmail(to, subject, content string) error {
	log.Printf("📧 发送邮件: %s -> %s: %s", to, subject, content)
	// 实际实现应该使用SMTP或邮件服务商API
	return nil
}

type smsService struct{}

func NewSMSService() SMSService {
	return &smsService{}
}

func (s *smsService) SendSMS(to, content string) error {
	log.Printf("📱 发送短信: %s -> %s", to, content)
	// 实际实现应该使用短信服务商API
	return nil
}

type wechatService struct{}

func NewWechatService() WechatService {
	return &wechatService{}
}

func (w *wechatService) SendMessage(openID, title, content string) error {
	log.Printf("💬 发送微信消息: %s -> %s: %s", openID, title, content)
	// 实际实现应该使用微信API
	return nil
}
