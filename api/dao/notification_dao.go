package dao

import (
	"patent-api/internal/model"
	"time"

	"gorm.io/gorm"
)

// NotificationDAO 通知数据访问对象
type NotificationDAO struct {
	db *gorm.DB
}

// NewNotificationDAO 创建通知DAO实例
func NewNotificationDAO(db *gorm.DB) *NotificationDAO {
	return &NotificationDAO{db: db}
}

// NotificationListQuery 通知列表查询参数
type NotificationListQuery struct {
	Page       int        `json:"page"`
	PageSize   int        `json:"page_size"`
	SHENQINGBH string     `json:"shenqingbh"`
	Type       string     `json:"type"`
	Status     string     `json:"status"`
	Priority   string     `json:"priority"`
	StartDate  *time.Time `json:"start_date"`
	EndDate    *time.Time `json:"end_date"`
	Recipient  string     `json:"recipient"`
	BatchID    string     `json:"batch_id"`
}

// NotificationListResult 通知列表结果
type NotificationListResult struct {
	List  []model.NotificationRecord `json:"list"`
	Total int64                      `json:"total"`
}

// NotificationStats 通知统计
type NotificationStats struct {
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

// CreateNotification 创建通知记录
func (dao *NotificationDAO) CreateNotification(notification *model.NotificationRecord) error {
	return dao.db.Create(notification).Error
}

// GetNotificationByID 根据ID获取通知记录
func (dao *NotificationDAO) GetNotificationByID(id uint) (*model.NotificationRecord, error) {
	var notification model.NotificationRecord
	err := dao.db.Where("id = ?", id).First(&notification).Error
	if err != nil {
		return nil, err
	}
	return &notification, nil
}

// UpdateNotification 更新通知记录
func (dao *NotificationDAO) UpdateNotification(notification *model.NotificationRecord) error {
	return dao.db.Save(notification).Error
}

// GetNotificationList 获取通知列表
func (dao *NotificationDAO) GetNotificationList(query *NotificationListQuery) (*NotificationListResult, error) {
	var notifications []model.NotificationRecord
	var total int64

	// 构建查询条件
	db := dao.db.Model(&model.NotificationRecord{})

	if query.SHENQINGBH != "" {
		db = db.Where("shenqingbh LIKE ?", "%"+query.SHENQINGBH+"%")
	}
	if query.Type != "" {
		db = db.Where("type = ?", query.Type)
	}
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}
	if query.Priority != "" {
		db = db.Where("priority = ?", query.Priority)
	}
	if query.Recipient != "" {
		db = db.Where("recipient LIKE ?", "%"+query.Recipient+"%")
	}
	if query.BatchID != "" {
		db = db.Where("batch_id = ?", query.BatchID)
	}
	if query.StartDate != nil {
		db = db.Where("created_at >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		db = db.Where("created_at <= ?", query.EndDate)
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	// 分页查询
	if query.Page > 0 && query.PageSize > 0 {
		offset := (query.Page - 1) * query.PageSize
		db = db.Offset(offset).Limit(query.PageSize)
	}

	// 排序
	db = db.Order("created_at DESC")

	if err := db.Find(&notifications).Error; err != nil {
		return nil, err
	}

	return &NotificationListResult{
		List:  notifications,
		Total: total,
	}, nil
}

// GetPendingNotifications 获取待处理的通知
func (dao *NotificationDAO) GetPendingNotifications() ([]model.NotificationRecord, error) {
	var notifications []model.NotificationRecord
	err := dao.db.Where("status = ? AND scheduled_time <= ?",
		model.NotificationStatusPending, time.Now()).
		Order("priority DESC, scheduled_time ASC").
		Find(&notifications).Error
	return notifications, err
}

// GetNotificationStats 获取通知统计
func (dao *NotificationDAO) GetNotificationStats() (*NotificationStats, error) {
	stats := &NotificationStats{
		ByType:     make(map[model.NotificationType]int),
		ByStatus:   make(map[model.NotificationStatus]int),
		ByPriority: make(map[model.NotificationPriority]int),
	}

	// 总体统计
	var totalSent, totalSuccess, totalFailed, totalPending int64

	dao.db.Model(&model.NotificationRecord{}).Count(&totalSent)
	dao.db.Model(&model.NotificationRecord{}).Where("status = ?", model.NotificationStatusSent).Count(&totalSuccess)
	dao.db.Model(&model.NotificationRecord{}).Where("status = ?", model.NotificationStatusFailed).Count(&totalFailed)
	dao.db.Model(&model.NotificationRecord{}).Where("status = ?", model.NotificationStatusPending).Count(&totalPending)

	stats.TotalSent = int(totalSent)
	stats.TotalSuccess = int(totalSuccess)
	stats.TotalFailed = int(totalFailed)
	stats.TotalPending = int(totalPending)

	// 计算成功率
	if totalSent > 0 {
		stats.SuccessRate = float64(totalSuccess) / float64(totalSent) * 100
	}

	// 按类型统计
	var typeStats []struct {
		Type  string `json:"type"`
		Count int    `json:"count"`
	}
	dao.db.Model(&model.NotificationRecord{}).
		Select("type, COUNT(*) as count").
		Group("type").
		Find(&typeStats)

	for _, stat := range typeStats {
		stats.ByType[model.NotificationType(stat.Type)] = stat.Count
	}

	// 按状态统计
	var statusStats []struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}
	dao.db.Model(&model.NotificationRecord{}).
		Select("status, COUNT(*) as count").
		Group("status").
		Find(&statusStats)

	for _, stat := range statusStats {
		stats.ByStatus[model.NotificationStatus(stat.Status)] = stat.Count
	}

	// 按优先级统计
	var priorityStats []struct {
		Priority string `json:"priority"`
		Count    int    `json:"count"`
	}
	dao.db.Model(&model.NotificationRecord{}).
		Select("priority, COUNT(*) as count").
		Group("priority").
		Find(&priorityStats)

	for _, stat := range priorityStats {
		stats.ByPriority[model.NotificationPriority(stat.Priority)] = stat.Count
	}

	// 最近24小时统计
	var recent24Hours int64
	dao.db.Model(&model.NotificationRecord{}).
		Where("created_at >= ?", time.Now().Add(-24*time.Hour)).
		Count(&recent24Hours)
	stats.Recent24Hours = int(recent24Hours)

	// 最近一周统计
	var recentWeek int64
	dao.db.Model(&model.NotificationRecord{}).
		Where("created_at >= ?", time.Now().Add(-7*24*time.Hour)).
		Count(&recentWeek)
	stats.RecentWeek = int(recentWeek)

	return stats, nil
}

// UpdateRetryTime 更新重试时间
func (dao *NotificationDAO) UpdateRetryTime(id uint, nextRetryTime time.Time) error {
	return dao.db.Model(&model.NotificationRecord{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"retry_count":     gorm.Expr("retry_count + 1"),
			"next_retry_time": nextRetryTime,
		}).Error
}

// DeleteNotification 删除通知记录
func (dao *NotificationDAO) DeleteNotification(id uint) error {
	return dao.db.Delete(&model.NotificationRecord{}, id).Error
}

// BatchDeleteNotifications 批量删除通知记录
func (dao *NotificationDAO) BatchDeleteNotifications(ids []uint) error {
	return dao.db.Delete(&model.NotificationRecord{}, ids).Error
}

// GetNotificationsByBatchID 根据批次ID获取通知列表
func (dao *NotificationDAO) GetNotificationsByBatchID(batchID string) ([]model.NotificationRecord, error) {
	var notifications []model.NotificationRecord
	err := dao.db.Where("batch_id = ?", batchID).
		Order("created_at ASC").
		Find(&notifications).Error
	return notifications, err
}

// MarkAsRead 标记为已读
func (dao *NotificationDAO) MarkAsRead(id uint) error {
	now := time.Now()
	return dao.db.Model(&model.NotificationRecord{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":    model.NotificationStatusRead,
			"read_time": &now,
		}).Error
}

// GetNotificationsByRecipient 根据收件人获取通知列表
func (dao *NotificationDAO) GetNotificationsByRecipient(recipient string, limit int) ([]model.NotificationRecord, error) {
	var notifications []model.NotificationRecord
	query := dao.db.Where("recipient = ?", recipient).
		Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&notifications).Error
	return notifications, err
}

// GetNotificationsByShenqingbh 根据申请号获取通知列表
func (dao *NotificationDAO) GetNotificationsByShenqingbh(shenqingbh string) ([]model.NotificationRecord, error) {
	var notifications []model.NotificationRecord
	err := dao.db.Where("shenqingbh = ?", shenqingbh).
		Order("created_at DESC").
		Find(&notifications).Error
	return notifications, err
}

// CleanupOldNotifications 清理旧的通知记录
func (dao *NotificationDAO) CleanupOldNotifications(days int) error {
	cutoffDate := time.Now().AddDate(0, 0, -days)
	return dao.db.Where("created_at < ? AND status IN (?)",
		cutoffDate,
		[]model.NotificationStatus{
			model.NotificationStatusSent,
			model.NotificationStatusFailed,
			model.NotificationStatusRead,
		}).
		Delete(&model.NotificationRecord{}).Error
}

// TemplateDAO 模板数据访问对象
type TemplateDAO struct {
	db *gorm.DB
}

// NewTemplateDAO 创建模板DAO实例
func NewTemplateDAO(db *gorm.DB) *TemplateDAO {
	return &TemplateDAO{db: db}
}

// GetTemplateByCode 根据模板代码获取模板
func (dao *TemplateDAO) GetTemplateByCode(code string) (*model.NotificationTemplate, error) {
	var template model.NotificationTemplate
	err := dao.db.Where("template_code = ? AND is_active = ?", code, true).
		First(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

// GetTemplatesByType 根据类型获取模板列表
func (dao *TemplateDAO) GetTemplatesByType(notificationType model.NotificationType) ([]model.NotificationTemplate, error) {
	var templates []model.NotificationTemplate
	err := dao.db.Where("type = ? AND is_active = ?", notificationType, true).
		Order("created_at DESC").
		Find(&templates).Error
	return templates, err
}

// CreateTemplate 创建模板
func (dao *TemplateDAO) CreateTemplate(template *model.NotificationTemplate) error {
	return dao.db.Create(template).Error
}

// UpdateTemplate 更新模板
func (dao *TemplateDAO) UpdateTemplate(template *model.NotificationTemplate) error {
	return dao.db.Save(template).Error
}

// DeleteTemplate 删除模板
func (dao *TemplateDAO) DeleteTemplate(id uint) error {
	return dao.db.Delete(&model.NotificationTemplate{}, id).Error
}

// ConfigDAO 配置数据访问对象
type ConfigDAO struct {
	db *gorm.DB
}

// NewConfigDAO 创建配置DAO实例
func NewConfigDAO(db *gorm.DB) *ConfigDAO {
	return &ConfigDAO{db: db}
}

// GetConfigByType 根据类型获取配置
func (dao *ConfigDAO) GetConfigByType(notificationType model.NotificationType) (*model.NotificationConfig, error) {
	var config model.NotificationConfig
	err := dao.db.Where("type = ? AND is_active = ?", notificationType, true).
		First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// GetDefaultConfig 获取默认配置
func (dao *ConfigDAO) GetDefaultConfig(notificationType model.NotificationType) (*model.NotificationConfig, error) {
	var config model.NotificationConfig
	err := dao.db.Where("type = ? AND is_default = ? AND is_active = ?",
		notificationType, true, true).
		First(&config).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// CreateConfig 创建配置
func (dao *ConfigDAO) CreateConfig(config *model.NotificationConfig) error {
	return dao.db.Create(config).Error
}

// UpdateConfig 更新配置
func (dao *ConfigDAO) UpdateConfig(config *model.NotificationConfig) error {
	return dao.db.Save(config).Error
}

// SystemNotificationDAO 系统通知数据访问对象
type SystemNotificationDAO struct {
	db *gorm.DB
}

// NewSystemNotificationDAO 创建系统通知DAO实例
func NewSystemNotificationDAO(db *gorm.DB) *SystemNotificationDAO {
	return &SystemNotificationDAO{db: db}
}

// CreateSystemNotification 创建系统通知
func (dao *SystemNotificationDAO) CreateSystemNotification(notification *model.NotificationRecord) error {
	// 系统通知的特殊处理逻辑
	// 可以存储到专门的系统通知表或者直接标记状态
	now := time.Now()
	notification.Status = model.NotificationStatusSent
	notification.SentTime = &now
	return dao.db.Save(notification).Error
}
