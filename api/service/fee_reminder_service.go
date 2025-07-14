package service

import (
	"patent-api/api/dao"
	"patent-api/internal/model"
	"time"

	"gorm.io/gorm"
)

// FeeReminderService 缴费提醒服务
type FeeReminderService struct {
	db  *gorm.DB
	dao *dao.FeeReminderDAO
}

// NewFeeReminderService 创建缴费提醒服务实例
func NewFeeReminderService(db *gorm.DB) *FeeReminderService {
	return &FeeReminderService{
		db:  db,
		dao: dao.NewFeeReminderDAO(db),
	}
}

// GetFeeReminderList 获取缴费提醒列表
func (s *FeeReminderService) GetFeeReminderList(query *dao.FeeReminderListQuery) (*dao.FeeReminderListResult, error) {
	return s.dao.GetFeeReminderList(query)
}

// GetFeeReminderByID 根据ID获取缴费提醒
func (s *FeeReminderService) GetFeeReminderByID(id uint) (*model.FeeReminder, error) {
	return s.dao.GetFeeReminderByID(id)
}

// CreateFeeReminder 创建缴费提醒
func (s *FeeReminderService) CreateFeeReminder(reminder *model.FeeReminder) error {
	// 设置创建时间
	reminder.CreatedAt = time.Now()
	reminder.UpdatedAt = time.Now()

	return s.dao.CreateFeeReminder(reminder)
}

// UpdateFeeReminder 更新缴费提醒
func (s *FeeReminderService) UpdateFeeReminder(reminder *model.FeeReminder) error {
	// 设置更新时间
	reminder.UpdatedAt = time.Now()

	return s.dao.UpdateFeeReminder(reminder)
}

// DeleteFeeReminder 删除缴费提醒
func (s *FeeReminderService) DeleteFeeReminder(id uint) error {
	return s.dao.DeleteFeeReminder(id)
}

// GetPendingFeeReminders 获取待发送的缴费提醒
func (s *FeeReminderService) GetPendingFeeReminders() ([]model.FeeReminder, error) {
	return s.dao.GetPendingFeeReminders()
}

// MarkFeeReminderAsSent 标记缴费提醒为已发送
func (s *FeeReminderService) MarkFeeReminderAsSent(id uint) error {
	return s.dao.MarkFeeReminderAsSent(id)
}

// GetFeeReminderStats 获取缴费提醒统计
func (s *FeeReminderService) GetFeeReminderStats() (map[string]interface{}, error) {
	return s.dao.GetFeeReminderStats()
}

// GetFeeRemindersByShenqingbh 根据申请号获取缴费提醒
func (s *FeeReminderService) GetFeeRemindersByShenqingbh(shenqingbh string) ([]model.FeeReminder, error) {
	query := &dao.FeeReminderListQuery{
		Page:       1,
		PageSize:   1000, // 获取所有记录
		SHENQINGBH: shenqingbh,
	}

	result, err := s.dao.GetFeeReminderList(query)
	if err != nil {
		return nil, err
	}

	return result.List, nil
}
