package dao

import (
	"fmt"
	"patent-api/internal/model"

	"gorm.io/gorm"
)

// NoticeReminderDAO 通知书提醒DAO
type NoticeReminderDAO struct {
	db *gorm.DB
}

// NewNoticeReminderDAO 创建通知书提醒DAO实例
func NewNoticeReminderDAO(db *gorm.DB) *NoticeReminderDAO {
	return &NoticeReminderDAO{db: db}
}

// CreateRule 创建通知书提醒规则
func (d *NoticeReminderDAO) CreateRule(rule *model.NoticeReminderRule) error {
	return d.db.Create(rule).Error
}

// GetRuleByID 根据ID获取通知书提醒规则
func (d *NoticeReminderDAO) GetRuleByID(id uint) (*model.NoticeReminderRule, error) {
	var rule model.NoticeReminderRule
	err := d.db.Where("id = ?", id).First(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

// GetRuleByNoticeCode 根据通知书编码获取提醒规则
func (d *NoticeReminderDAO) GetRuleByNoticeCode(noticeCode string) (*model.NoticeReminderRule, error) {
	var rule model.NoticeReminderRule
	err := d.db.Where("notice_code = ? AND is_active = ?", noticeCode, true).First(&rule).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &rule, nil
}

// GetAllRules 获取所有通知书提醒规则
func (d *NoticeReminderDAO) GetAllRules() ([]model.NoticeReminderRule, error) {
	var rules []model.NoticeReminderRule
	err := d.db.Order("priority DESC, notice_code ASC").Find(&rules).Error
	return rules, err
}

// GetActiveRules 获取活跃的通知书提醒规则
func (d *NoticeReminderDAO) GetActiveRules() ([]model.NoticeReminderRule, error) {
	var rules []model.NoticeReminderRule
	err := d.db.Where("is_active = ?", true).Order("priority DESC, notice_code ASC").Find(&rules).Error
	return rules, err
}

// UpdateRule 更新通知书提醒规则
func (d *NoticeReminderDAO) UpdateRule(rule *model.NoticeReminderRule) error {
	return d.db.Save(rule).Error
}

// DeleteRule 删除通知书提醒规则
func (d *NoticeReminderDAO) DeleteRule(id uint) error {
	return d.db.Delete(&model.NoticeReminderRule{}, id).Error
}

// GetReminderByNoticeAndRule 根据通知书ID和规则ID获取提醒记录
func (d *NoticeReminderDAO) GetReminderByNoticeAndRule(noticeID uint, ruleID uint) (*model.NoticeReminderRule, error) {
	var rule model.NoticeReminderRule
	err := d.db.Where("id = ?", ruleID).First(&rule).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &rule, nil
}

// GetRulesByReminderType 根据提醒类型获取规则
func (d *NoticeReminderDAO) GetRulesByReminderType(reminderType model.NoticeReminderType) ([]model.NoticeReminderRule, error) {
	var rules []model.NoticeReminderRule
	err := d.db.Where("reminder_type = ? AND is_active = ?", reminderType, true).
		Order("priority DESC, notice_code ASC").Find(&rules).Error
	return rules, err
}

// GetRulesByPriority 根据优先级获取规则
func (d *NoticeReminderDAO) GetRulesByPriority(priority int) ([]model.NoticeReminderRule, error) {
	var rules []model.NoticeReminderRule
	err := d.db.Where("priority = ? AND is_active = ?", priority, true).
		Order("notice_code ASC").Find(&rules).Error
	return rules, err
}

// BatchUpdateRules 批量更新规则
func (d *NoticeReminderDAO) BatchUpdateRules(rules []model.NoticeReminderRule) error {
	return d.db.Transaction(func(tx *gorm.DB) error {
		for _, rule := range rules {
			if err := tx.Save(&rule).Error; err != nil {
				return fmt.Errorf("更新规则失败 (ID: %d): %v", rule.ID, err)
			}
		}
		return nil
	})
}

// GetRulesStats 获取规则统计信息
func (d *NoticeReminderDAO) GetRulesStats() (map[string]interface{}, error) {
	var stats struct {
		TotalRules   int64 `json:"total_rules"`
		ActiveRules  int64 `json:"active_rules"`
		ForwardRules int64 `json:"forward_rules"`
		TimeRules    int64 `json:"time_rules"`
		InformRules  int64 `json:"inform_rules"`
	}

	// 总规则数
	if err := d.db.Model(&model.NoticeReminderRule{}).Count(&stats.TotalRules).Error; err != nil {
		return nil, err
	}

	// 活跃规则数
	if err := d.db.Model(&model.NoticeReminderRule{}).Where("is_active = ?", true).Count(&stats.ActiveRules).Error; err != nil {
		return nil, err
	}

	// 转发提醒规则数
	if err := d.db.Model(&model.NoticeReminderRule{}).Where("reminder_type = ? AND is_active = ?", model.NoticeReminderTypeForward, true).Count(&stats.ForwardRules).Error; err != nil {
		return nil, err
	}

	// 时间提醒规则数
	if err := d.db.Model(&model.NoticeReminderRule{}).Where("reminder_type = ? AND is_active = ?", model.NoticeReminderTypeTime, true).Count(&stats.TimeRules).Error; err != nil {
		return nil, err
	}

	// 转发告知规则数
	if err := d.db.Model(&model.NoticeReminderRule{}).Where("reminder_type = ? AND is_active = ?", model.NoticeReminderTypeInform, true).Count(&stats.InformRules).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_rules":   stats.TotalRules,
		"active_rules":  stats.ActiveRules,
		"forward_rules": stats.ForwardRules,
		"time_rules":    stats.TimeRules,
		"inform_rules":  stats.InformRules,
	}, nil
}

// SearchRules 搜索规则
func (d *NoticeReminderDAO) SearchRules(keyword string, reminderType model.NoticeReminderType, isActive *bool) ([]model.NoticeReminderRule, error) {
	query := d.db.Model(&model.NoticeReminderRule{})

	if keyword != "" {
		query = query.Where("notice_code LIKE ? OR notice_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	if reminderType != "" {
		query = query.Where("reminder_type = ?", reminderType)
	}

	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}

	var rules []model.NoticeReminderRule
	err := query.Order("priority DESC, notice_code ASC").Find(&rules).Error
	return rules, err
}

// InitializeDefaultRules 初始化默认规则
func (d *NoticeReminderDAO) InitializeDefaultRules() error {
	defaultRules := []model.NoticeReminderRule{
		{NoticeCode: "200101", NoticeName: "专利申请受理通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200021", NoticeName: "费用减缴审批通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "200602", NoticeName: "办理登记手续通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "200028", NoticeName: "手续合格通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200701", NoticeName: "缴费通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "210401", NoticeName: "第一次审查意见通知书 发明", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 3}, {NoticeCode: "210304", NoticeName: "发明专利申请初步审查合格通知书", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "220302", NoticeName: "第N次补正通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "220301", NoticeName: "第N次审查意见通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "210308", NoticeName: "发明专利申请公布及进入实质审查通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "210403", NoticeName: "第N次审查意见通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "200103", NoticeName: "缴纳申请费通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "210305", NoticeName: "发明专利申请公布通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200020", NoticeName: "审查业务专用函", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200023", NoticeName: "视为未提出通知书", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200022", NoticeName: "视为撤回通知书", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200702", NoticeName: "专利权终止通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "210407", NoticeName: "驳回决定", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200305", NoticeName: "驳回决定", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "230301", NoticeName: "第N次补正通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "210308", NoticeName: "发明专利申请公布及进入实质审查通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "400003", NoticeName: "外观设计专利证书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200601", NoticeName: "视为放弃取得专利权通知书", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200026", NoticeName: "恢复权利请求审批通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "230302", NoticeName: "第N次审查意见通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "210307", NoticeName: "发明专利申请进入实质审查阶段通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200029", NoticeName: "办理手续补正通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "200027", NoticeName: "退款审批通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200301", NoticeName: "重新确定申请日通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200032", NoticeName: "办理恢复权利手续补正通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "200905", NoticeName: "复审请求受理通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "200025", NoticeName: "修改更正通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200912", NoticeName: "复审决定书（首页）", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200024", NoticeName: "延长期限审批通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200031", NoticeName: "补缴费用通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "210306", NoticeName: "实审请求期限届满前通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200047", NoticeName: "专利申请停止优先审查通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200102", NoticeName: "文件不受理通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200913", NoticeName: "复审案件结案通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
	}

	return d.db.Transaction(func(tx *gorm.DB) error {
		for _, rule := range defaultRules {
			rule.Description = fmt.Sprintf("通知书提醒规则 - %s", rule.NoticeName)
			if err := tx.Create(&rule).Error; err != nil {
				return fmt.Errorf("创建默认规则失败 (编码: %s): %v", rule.NoticeCode, err)
			}
		}
		return nil
	})
}
