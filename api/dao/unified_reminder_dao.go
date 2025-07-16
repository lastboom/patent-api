package dao

import (
	"fmt"
	"patent-api/internal/model"
	"time"

	"gorm.io/gorm"
)

// UnifiedReminderDAO 统一提醒DAO
type UnifiedReminderDAO struct {
	db *gorm.DB
}

// NewUnifiedReminderDAO 创建统一提醒DAO实例
func NewUnifiedReminderDAO(db *gorm.DB) *UnifiedReminderDAO {
	return &UnifiedReminderDAO{db: db}
}

// CreateRule 创建提醒规则
func (d *UnifiedReminderDAO) CreateRule(rule *model.UnifiedReminderRule) error {
	return d.db.Create(rule).Error
}

// GetRuleByID 根据ID获取提醒规则
func (d *UnifiedReminderDAO) GetRuleByID(id uint) (*model.UnifiedReminderRule, error) {
	var rule model.UnifiedReminderRule
	err := d.db.Where("id = ?", id).First(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

// GetRuleByCode 根据规则代码获取提醒规则
func (d *UnifiedReminderDAO) GetRuleByCode(ruleCode string) (*model.UnifiedReminderRule, error) {
	var rule model.UnifiedReminderRule
	err := d.db.Where("rule_code = ? AND is_active = ?", ruleCode, true).First(&rule).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &rule, nil
}

// GetAllRules 获取所有提醒规则
func (d *UnifiedReminderDAO) GetAllRules() ([]model.UnifiedReminderRule, error) {
	var rules []model.UnifiedReminderRule
	err := d.db.Order("priority DESC, rule_code ASC").Find(&rules).Error
	return rules, err
}

// GetActiveRules 获取活跃的提醒规则
func (d *UnifiedReminderDAO) GetActiveRules() ([]model.UnifiedReminderRule, error) {
	var rules []model.UnifiedReminderRule
	err := d.db.Where("is_active = ?", true).Order("priority DESC, rule_code ASC").Find(&rules).Error
	return rules, err
}

// GetRulesByType 根据提醒类型获取规则
func (d *UnifiedReminderDAO) GetRulesByType(reminderType model.ReminderType) ([]model.UnifiedReminderRule, error) {
	var rules []model.UnifiedReminderRule
	err := d.db.Where("reminder_type = ? AND is_active = ?", reminderType, true).
		Order("priority DESC, rule_code ASC").Find(&rules).Error
	return rules, err
}

// GetRulesByCategory 根据分类获取规则
func (d *UnifiedReminderDAO) GetRulesByCategory(category model.ReminderCategory) ([]model.UnifiedReminderRule, error) {
	var rules []model.UnifiedReminderRule
	err := d.db.Where("category = ? AND is_active = ?", category, true).
		Order("priority DESC, rule_code ASC").Find(&rules).Error
	return rules, err
}

// UpdateRule 更新提醒规则
func (d *UnifiedReminderDAO) UpdateRule(rule *model.UnifiedReminderRule) error {
	return d.db.Save(rule).Error
}

// DeleteRule 删除提醒规则
func (d *UnifiedReminderDAO) DeleteRule(id uint) error {
	return d.db.Delete(&model.UnifiedReminderRule{}, id).Error
}

// CreateReminder 创建提醒记录
func (d *UnifiedReminderDAO) CreateReminder(reminder *model.UnifiedReminderRecord) error {
	return d.db.Create(reminder).Error
}

// GetReminderByID 根据ID获取提醒记录
func (d *UnifiedReminderDAO) GetReminderByID(id uint) (*model.UnifiedReminderRecord, error) {
	var reminder model.UnifiedReminderRecord
	err := d.db.Preload("Rule").Where("id = ?", id).First(&reminder).Error
	if err != nil {
		return nil, err
	}
	return &reminder, nil
}

// GetRemindersByShenqingbh 根据申请号获取提醒记录
func (d *UnifiedReminderDAO) GetRemindersByShenqingbh(shenqingbh string) ([]model.UnifiedReminderRecord, error) {
	var reminders []model.UnifiedReminderRecord
	err := d.db.Preload("Rule").Where("shenqingbh = ?", shenqingbh).
		Order("created_at DESC").Find(&reminders).Error
	return reminders, err
}

// GetPendingReminders 获取待处理的提醒记录
func (d *UnifiedReminderDAO) GetPendingReminders() ([]model.UnifiedReminderRecord, error) {
	var reminders []model.UnifiedReminderRecord
	err := d.db.Preload("Rule").Where("status = ? AND scheduled_time <= ?",
		model.ReminderStatusPending, time.Now()).
		Order("priority DESC, scheduled_time ASC").Find(&reminders).Error
	return reminders, err
}

// GetReminderList 获取提醒记录列表
func (d *UnifiedReminderDAO) GetReminderList(query *model.ReminderListQuery) (*model.ReminderListResult, error) {
	db := d.db.Model(&model.UnifiedReminderRecord{}).Preload("Rule")

	// 申请号筛选
	if query.SHENQINGBH != "" {
		db = db.Where("shenqingbh = ?", query.SHENQINGBH)
	}

	// 提醒类型筛选
	if query.ReminderType != "" {
		db = db.Where("reminder_type = ?", query.ReminderType)
	}

	// 分类筛选
	if query.Category != "" {
		db = db.Where("category = ?", query.Category)
	}

	// 优先级筛选
	if query.Priority != "" {
		db = db.Where("priority = ?", query.Priority)
	}

	// 状态筛选
	if query.Status != "" {
		db = db.Where("status = ?", query.Status)
	}

	// 日期范围筛选
	if query.StartDate != nil {
		db = db.Where("created_at >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		db = db.Where("created_at <= ?", query.EndDate)
	}

	// 批次ID筛选
	if query.BatchID != "" {
		db = db.Where("batch_id = ?", query.BatchID)
	}

	// 获取总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("获取提醒记录总数失败: %v", err)
	}

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	var reminders []model.UnifiedReminderRecord
	if err := db.Offset(offset).Limit(query.PageSize).
		Order("created_at DESC").Find(&reminders).Error; err != nil {
		return nil, fmt.Errorf("查询提醒记录列表失败: %v", err)
	}

	// 获取统计信息
	stats, err := d.getReminderStats()
	if err != nil {
		return nil, fmt.Errorf("获取统计信息失败: %v", err)
	}

	return &model.ReminderListResult{
		List:  reminders,
		Total: total,
		Stats: *stats,
	}, nil
}

// UpdateReminderStatus 更新提醒记录状态
func (d *UnifiedReminderDAO) UpdateReminderStatus(id uint, status model.ReminderStatus) error {
	updates := map[string]interface{}{
		"status": status,
	}

	switch status {
	case model.ReminderStatusSent:
		now := time.Now()
		updates["sent_time"] = &now
	case model.ReminderStatusRead:
		now := time.Now()
		updates["read_time"] = &now
	}

	return d.db.Model(&model.UnifiedReminderRecord{}).Where("id = ?", id).Updates(updates).Error
}

// UpdateReminderRetryCount 更新重试次数
func (d *UnifiedReminderDAO) UpdateReminderRetryCount(id uint, retryCount int, errorMessage string) error {
	return d.db.Model(&model.UnifiedReminderRecord{}).Where("id = ?", id).Updates(map[string]interface{}{
		"retry_count":   retryCount,
		"error_message": errorMessage,
	}).Error
}

// DeleteReminder 删除提醒记录
func (d *UnifiedReminderDAO) DeleteReminder(id uint) error {
	return d.db.Delete(&model.UnifiedReminderRecord{}, id).Error
}

// getReminderStats 获取提醒统计信息
func (d *UnifiedReminderDAO) getReminderStats() (*model.ReminderStats, error) {
	stats := &model.ReminderStats{
		ByType:     make(map[model.ReminderType]int64),
		ByCategory: make(map[string]int64),
		ByPriority: make(map[model.ReminderPriority]int64),
		ByStatus:   make(map[model.ReminderStatus]int64),
	}

	// 总数统计
	if err := d.db.Model(&model.UnifiedReminderRecord{}).Count(&stats.TotalReminders).Error; err != nil {
		return nil, err
	}

	// 状态统计
	if err := d.db.Model(&model.UnifiedReminderRecord{}).Where("status = ?", model.ReminderStatusPending).Count(&stats.PendingReminders).Error; err != nil {
		return nil, err
	}
	if err := d.db.Model(&model.UnifiedReminderRecord{}).Where("status = ?", model.ReminderStatusActive).Count(&stats.ActiveReminders).Error; err != nil {
		return nil, err
	}
	if err := d.db.Model(&model.UnifiedReminderRecord{}).Where("status = ?", model.ReminderStatusSent).Count(&stats.SentReminders).Error; err != nil {
		return nil, err
	}
	if err := d.db.Model(&model.UnifiedReminderRecord{}).Where("status = ?", model.ReminderStatusExpired).Count(&stats.ExpiredReminders).Error; err != nil {
		return nil, err
	}

	// 按类型统计
	var typeStats []struct {
		ReminderType model.ReminderType `json:"reminder_type"`
		Count        int64              `json:"count"`
	}
	if err := d.db.Model(&model.UnifiedReminderRecord{}).
		Select("reminder_type, count(*) as count").
		Group("reminder_type").Find(&typeStats).Error; err != nil {
		return nil, err
	}
	for _, stat := range typeStats {
		stats.ByType[stat.ReminderType] = stat.Count
	}

	// 按分类统计
	var categoryStats []struct {
		Category string `json:"category"`
		Count    int64  `json:"count"`
	}
	if err := d.db.Model(&model.UnifiedReminderRecord{}).
		Select("category, count(*) as count").
		Group("category").Find(&categoryStats).Error; err != nil {
		return nil, err
	}
	for _, stat := range categoryStats {
		stats.ByCategory[stat.Category] = stat.Count
	}

	// 按优先级统计
	var priorityStats []struct {
		Priority model.ReminderPriority `json:"priority"`
		Count    int64                  `json:"count"`
	}
	if err := d.db.Model(&model.UnifiedReminderRecord{}).
		Select("priority, count(*) as count").
		Group("priority").Find(&priorityStats).Error; err != nil {
		return nil, err
	}
	for _, stat := range priorityStats {
		stats.ByPriority[stat.Priority] = stat.Count
	}

	// 按状态统计
	var statusStats []struct {
		Status model.ReminderStatus `json:"status"`
		Count  int64                `json:"count"`
	}
	if err := d.db.Model(&model.UnifiedReminderRecord{}).
		Select("status, count(*) as count").
		Group("status").Find(&statusStats).Error; err != nil {
		return nil, err
	}
	for _, stat := range statusStats {
		stats.ByStatus[stat.Status] = stat.Count
	}

	// 最近24小时
	if err := d.db.Model(&model.UnifiedReminderRecord{}).
		Where("created_at >= ?", time.Now().AddDate(0, 0, -1)).
		Count(&stats.Recent24Hours).Error; err != nil {
		return nil, err
	}

	// 最近一周
	if err := d.db.Model(&model.UnifiedReminderRecord{}).
		Where("created_at >= ?", time.Now().AddDate(0, 0, -7)).
		Count(&stats.RecentWeek).Error; err != nil {
		return nil, err
	}

	return stats, nil
}

// InitializeDefaultRules 初始化默认规则
func (d *UnifiedReminderDAO) InitializeDefaultRules() error {
	defaultRules := []model.UnifiedReminderRule{
		// 缴费提醒规则
		{
			RuleName:          "年费缴费提醒",
			RuleCode:          "fee_annual_reminder",
			ReminderType:      model.ReminderTypeFee,
			Category:          model.ReminderCategoryAnnualFee,
			AdvanceDays:       30,
			Priority:          model.ReminderPriorityHigh,
			NotificationTypes: "email,sms,system",
			IsActive:          true,
			Description:       "专利年费缴费提醒，提前30天通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "维持费缴费提醒",
			RuleCode:          "fee_maintenance_reminder",
			ReminderType:      model.ReminderTypeFee,
			Category:          model.ReminderCategoryMaintenanceFee,
			AdvanceDays:       30,
			Priority:          model.ReminderPriorityHigh,
			NotificationTypes: "email,sms,system",
			IsActive:          true,
			Description:       "专利维持费缴费提醒，提前30天通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "滞纳金提醒",
			RuleCode:          "fee_late_reminder",
			ReminderType:      model.ReminderTypeFee,
			Category:          model.ReminderCategoryLateFee,
			AdvanceDays:       0,
			Priority:          model.ReminderPriorityCritical,
			NotificationTypes: "email,sms,wechat,system",
			IsActive:          true,
			Description:       "专利缴费滞纳金提醒，立即通知",
			CreatedBy:         "system",
		},

		// 通知书提醒规则
		{
			RuleName:          "审查意见通知书答复提醒",
			RuleCode:          "notice_response_reminder",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryResponse,
			AdvanceDays:       7,
			Priority:          model.ReminderPriorityUrgent,
			NotificationTypes: "email,sms,wechat,system",
			IsActive:          true,
			Description:       "审查意见通知书答复期限提醒，提前7天通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "补正通知书答复提醒",
			RuleCode:          "notice_correction_reminder",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryResponse,
			AdvanceDays:       7,
			Priority:          model.ReminderPriorityUrgent,
			NotificationTypes: "email,sms,wechat,system",
			IsActive:          true,
			Description:       "补正通知书答复期限提醒，提前7天通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "通知书转发提醒",
			RuleCode:          "notice_forward_reminder",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryForward,
			AdvanceDays:       0,
			Priority:          model.ReminderPriorityNormal,
			NotificationTypes: "email,system",
			IsActive:          true,
			Description:       "通知书转发提醒，立即通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "通知书告知提醒",
			RuleCode:          "notice_inform_reminder",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryInform,
			AdvanceDays:       0,
			Priority:          model.ReminderPriorityNormal,
			NotificationTypes: "email,system",
			IsActive:          true,
			Description:       "通知书告知提醒，立即通知",
			CreatedBy:         "system",
		},
	}

	return d.db.Transaction(func(tx *gorm.DB) error {
		for _, rule := range defaultRules {
			if err := tx.Create(&rule).Error; err != nil {
				return fmt.Errorf("创建默认规则失败 (代码: %s): %v", rule.RuleCode, err)
			}
		}
		return nil
	})
}
