package dao

import (
	"fmt"
	"patent-api/internal/model"
	"time"

	"gorm.io/gorm"
)

// FeeReminderDAO 缴费提醒数据访问层
type FeeReminderDAO struct {
	db *gorm.DB
}

// NewFeeReminderDAO 创建缴费提醒DAO实例
func NewFeeReminderDAO(db *gorm.DB) *FeeReminderDAO {
	return &FeeReminderDAO{db: db}
}

// FeeReminderListQuery 缴费提醒列表查询参数
type FeeReminderListQuery struct {
	Page         int        `json:"page"`
	PageSize     int        `json:"page_size"`
	SHENQINGBH   string     `json:"shenqingbh"`
	ReminderType string     `json:"reminder_type"`
	IsSent       *bool      `json:"is_sent"`
	StartDate    *time.Time `json:"start_date"`
	EndDate      *time.Time `json:"end_date"`
}

// FeeReminderListResult 缴费提醒列表结果
type FeeReminderListResult struct {
	List  []model.FeeReminder `json:"list"`
	Total int64               `json:"total"`
}

// GetFeeReminderList 获取缴费提醒列表
func (d *FeeReminderDAO) GetFeeReminderList(query *FeeReminderListQuery) (*FeeReminderListResult, error) {
	var reminders []model.FeeReminder
	var total int64

	// 构建查询
	db := d.db.Model(&model.FeeReminder{})

	// 添加过滤条件
	if query.SHENQINGBH != "" {
		db = db.Where("shenqingbh LIKE ?", "%"+query.SHENQINGBH+"%")
	}
	if query.ReminderType != "" {
		db = db.Where("reminder_type = ?", query.ReminderType)
	}
	if query.IsSent != nil {
		db = db.Where("is_sent = ?", *query.IsSent)
	}
	if query.StartDate != nil {
		db = db.Where("reminder_date >= ?", *query.StartDate)
	}
	if query.EndDate != nil {
		db = db.Where("reminder_date <= ?", *query.EndDate)
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("获取缴费提醒总数失败: %v", err)
	}

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	if err := db.Offset(offset).Limit(query.PageSize).Order("reminder_date DESC").Find(&reminders).Error; err != nil {
		return nil, fmt.Errorf("获取缴费提醒列表失败: %v", err)
	}

	return &FeeReminderListResult{
		List:  reminders,
		Total: total,
	}, nil
}

// GetFeeReminderByID 根据ID获取缴费提醒
func (d *FeeReminderDAO) GetFeeReminderByID(id uint) (*model.FeeReminder, error) {
	var reminder model.FeeReminder
	if err := d.db.Where("id = ?", id).First(&reminder).Error; err != nil {
		return nil, fmt.Errorf("获取缴费提醒失败: %v", err)
	}
	return &reminder, nil
}

// CreateFeeReminder 创建缴费提醒
func (d *FeeReminderDAO) CreateFeeReminder(reminder *model.FeeReminder) error {
	if err := d.db.Create(reminder).Error; err != nil {
		return fmt.Errorf("创建缴费提醒失败: %v", err)
	}
	return nil
}

// UpdateFeeReminder 更新缴费提醒
func (d *FeeReminderDAO) UpdateFeeReminder(reminder *model.FeeReminder) error {
	if err := d.db.Save(reminder).Error; err != nil {
		return fmt.Errorf("更新缴费提醒失败: %v", err)
	}
	return nil
}

// DeleteFeeReminder 删除缴费提醒
func (d *FeeReminderDAO) DeleteFeeReminder(id uint) error {
	if err := d.db.Delete(&model.FeeReminder{}, id).Error; err != nil {
		return fmt.Errorf("删除缴费提醒失败: %v", err)
	}
	return nil
}

// GetPendingFeeReminders 获取待发送的缴费提醒
func (d *FeeReminderDAO) GetPendingFeeReminders() ([]model.FeeReminder, error) {
	var reminders []model.FeeReminder
	if err := d.db.Where("is_sent = ? AND reminder_date <= ?", false, time.Now()).Find(&reminders).Error; err != nil {
		return nil, fmt.Errorf("获取待发送缴费提醒失败: %v", err)
	}
	return reminders, nil
}

// MarkFeeReminderAsSent 标记缴费提醒为已发送
func (d *FeeReminderDAO) MarkFeeReminderAsSent(id uint) error {
	now := time.Now()
	if err := d.db.Model(&model.FeeReminder{}).Where("id = ?", id).Updates(map[string]interface{}{
		"is_sent":   true,
		"sent_date": &now,
	}).Error; err != nil {
		return fmt.Errorf("标记缴费提醒为已发送失败: %v", err)
	}
	return nil
}

// GetFeeReminderStats 获取缴费提醒统计
func (d *FeeReminderDAO) GetFeeReminderStats() (map[string]interface{}, error) {
	var totalCount int64
	var pendingCount int64
	var sentCount int64

	// 总数
	if err := d.db.Model(&model.FeeReminder{}).Count(&totalCount).Error; err != nil {
		return nil, fmt.Errorf("获取缴费提醒总数失败: %v", err)
	}

	// 待发送数
	if err := d.db.Model(&model.FeeReminder{}).Where("is_sent = ?", false).Count(&pendingCount).Error; err != nil {
		return nil, fmt.Errorf("获取待发送缴费提醒数失败: %v", err)
	}

	// 已发送数
	if err := d.db.Model(&model.FeeReminder{}).Where("is_sent = ?", true).Count(&sentCount).Error; err != nil {
		return nil, fmt.Errorf("获取已发送缴费提醒数失败: %v", err)
	}

	return map[string]interface{}{
		"total_count":   totalCount,
		"pending_count": pendingCount,
		"sent_count":    sentCount,
	}, nil
}
