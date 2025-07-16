package parser

import (
	"encoding/json"
	"fmt"
	"log"
	"patent-api/internal/model"
	"strings"
	"time"

	"gorm.io/gorm"
)

// TriggerCondition 触发条件结构
type TriggerCondition struct {
	Keywords    []string `json:"keywords"`     // 关键词列表
	NoticeCodes []string `json:"notice_codes"` // 通知书代码列表
}

// ReminderGenerator 提醒生成器
type ReminderGenerator struct {
	db *gorm.DB
}

// NewReminderGenerator 创建新的提醒生成器
func NewReminderGenerator(db *gorm.DB) *ReminderGenerator {
	return &ReminderGenerator{
		db: db,
	}
}

// GenerateRemindersForNotice 为通知书生成提醒
func (rg *ReminderGenerator) GenerateRemindersForNotice(notice *model.PatentNotice) error {
	log.Printf("🔔 为通知书生成提醒: %s - %s", notice.SHENQINGBH, notice.TONGZHISMC)

	// 获取活跃的提醒规则
	rules, err := rg.getActiveRules()
	if err != nil {
		return fmt.Errorf("获取提醒规则失败: %v", err)
	}

	// 根据通知书类型和内容应用规则
	for _, rule := range rules {
		if rg.shouldApplyRule(notice, rule) {
			err := rg.createReminder(notice, rule)
			if err != nil {
				log.Printf("创建提醒失败: %v", err)
				continue
			}
		}
	}

	return nil
}

// getActiveRules 获取活跃的提醒规则
func (rg *ReminderGenerator) getActiveRules() ([]model.UnifiedReminderRule, error) {
	var rules []model.UnifiedReminderRule
	err := rg.db.Where("is_active = ?", true).Find(&rules).Error
	return rules, err
}

// shouldApplyRule 判断是否应该应用规则
func (rg *ReminderGenerator) shouldApplyRule(notice *model.PatentNotice, rule model.UnifiedReminderRule) bool {
	// 解析触发条件
	condition, err := rg.parseTriggerCondition(rule.TriggerCondition)
	if err != nil {
		log.Printf("解析触发条件失败: %v", err)
		return false
	}

	// 根据提醒类型进行不同的匹配逻辑
	switch rule.ReminderType {
	case model.ReminderTypeFee:
		return rg.matchFeeRule(notice, condition)
	case model.ReminderTypeNotice:
		return rg.matchNoticeRule(notice, condition)
	default:
		return false
	}
}

// parseTriggerCondition 解析触发条件JSON
func (rg *ReminderGenerator) parseTriggerCondition(conditionStr string) (*TriggerCondition, error) {
	if conditionStr == "" {
		return &TriggerCondition{
			Keywords:    []string{},
			NoticeCodes: []string{},
		}, nil
	}

	var condition TriggerCondition
	err := json.Unmarshal([]byte(conditionStr), &condition)
	if err != nil {
		return nil, fmt.Errorf("解析触发条件JSON失败: %v", err)
	}

	return &condition, nil
}

// matchFeeRule 匹配缴费规则
func (rg *ReminderGenerator) matchFeeRule(notice *model.PatentNotice, condition *TriggerCondition) bool {
	// 缴费规则只匹配包含缴费关键词的通知书
	noticeName := notice.TONGZHISMC

	// 检查关键词匹配
	for _, keyword := range condition.Keywords {
		if contains(noticeName, keyword) {
			return true
		}
	}

	return false
}

// matchNoticeRule 匹配通知书规则
func (rg *ReminderGenerator) matchNoticeRule(notice *model.PatentNotice, condition *TriggerCondition) bool {
	noticeName := notice.TONGZHISMC
	noticeCode := notice.TONGZHISBH

	// 首先检查通知书代码匹配（精确匹配）
	if len(condition.NoticeCodes) > 0 {
		for _, code := range condition.NoticeCodes {
			if noticeCode == code {
				return true
			}
		}
	}

	// 然后检查关键词匹配
	if len(condition.Keywords) > 0 {
		for _, keyword := range condition.Keywords {
			if contains(noticeName, keyword) {
				return true
			}
		}
	}

	// 如果是其他通知书告知提醒（关键词为空），则匹配所有通知书
	if len(condition.Keywords) == 0 && len(condition.NoticeCodes) == 0 {
		return true
	}

	return false
}

// createReminder 创建提醒记录
func (rg *ReminderGenerator) createReminder(notice *model.PatentNotice, rule model.UnifiedReminderRule) error {
	// 计算提醒日期和截止日期
	dueDate, reminderDate := rg.calculateDates(notice, rule)

	// 检查是否已存在相同的提醒
	exists, err := rg.checkReminderExists(notice.SHENQINGBH, rule.ID)
	if err != nil {
		return err
	}
	if exists {
		log.Printf("提醒已存在: %s - %s", notice.SHENQINGBH, rule.RuleName)
		return nil
	}

	// 生成批次ID
	batchID := fmt.Sprintf("batch_%d", time.Now().Unix())

	// 创建提醒记录
	reminder := model.UnifiedReminderRecord{
		BatchID:       batchID,
		RuleID:        rule.ID,
		SHENQINGBH:    notice.SHENQINGBH,
		ReminderType:  rule.ReminderType,
		Category:      rule.Category,
		Priority:      rule.Priority,
		Status:        model.ReminderStatusPending,
		Subject:       rg.generateSubject(notice, rule),
		Content:       rg.generateContent(notice, rule),
		DueDate:       dueDate,
		ReminderDate:  reminderDate,
		ScheduledTime: time.Now(),
		RetryCount:    0,
		Metadata:      "{}",
	}

	err = rg.db.Create(&reminder).Error
	if err != nil {
		return fmt.Errorf("创建提醒记录失败: %v", err)
	}

	log.Printf("✅ 创建提醒成功: %s - %s", notice.SHENQINGBH, rule.RuleName)
	return nil
}

// calculateDates 计算截止日期和提醒日期
func (rg *ReminderGenerator) calculateDates(notice *model.PatentNotice, rule model.UnifiedReminderRule) (*time.Time, *time.Time) {
	var dueDate time.Time
	var reminderDate time.Time

	// 根据规则类型和通知书类型计算截止日期
	switch rule.ReminderType {
	case model.ReminderTypeFee:
		dueDate = rg.calculateFeeDueDate(notice, rule)
	case model.ReminderTypeNotice:
		dueDate = rg.calculateNoticeDueDate(notice, rule)
	default:
		// 默认使用通知书日期加上30天
		if notice.FAWENRQ != nil {
			dueDate = notice.FAWENRQ.AddDate(0, 0, 30)
		} else {
			dueDate = time.Now().AddDate(0, 0, 30)
		}
	}

	// 计算提醒日期（提前规则指定的天数）
	reminderDate = dueDate.AddDate(0, 0, -rule.AdvanceDays)

	return &dueDate, &reminderDate
}

// calculateFeeDueDate 计算缴费截止日期
func (rg *ReminderGenerator) calculateFeeDueDate(notice *model.PatentNotice, rule model.UnifiedReminderRule) time.Time {
	if notice.SHENQINGR != nil {
		// 基于申请日期计算年费截止日期
		return notice.SHENQINGR.AddDate(1, 0, 0)
	}
	return time.Now().AddDate(0, 0, 30)
}

// calculateNoticeDueDate 计算通知书截止日期
func (rg *ReminderGenerator) calculateNoticeDueDate(notice *model.PatentNotice, rule model.UnifiedReminderRule) time.Time {
	if notice.FAWENRQ == nil {
		return time.Now().AddDate(0, 0, 30)
	}

	// 根据通知书代码和类型计算不同的答复期限
	noticeCode := notice.TONGZHISBH
	noticeName := notice.TONGZHISMC

	// 特定通知书代码的截止日期计算
	switch noticeCode {
	case "200905": // 复审请求受理通知书
		return notice.FAWENRQ.AddDate(0, 2, 0) // 发文日+2个月
	case "200601": // 视为放弃取得专利权通知书
		return notice.FAWENRQ.AddDate(0, 0, 7) // 转发告知，7天内处理
	case "200027": // 退款审批通知书
		return notice.FAWENRQ.AddDate(0, 0, 1) // 立即提醒并转发，1天内处理
	}

	// 根据通知书名称计算截止日期
	if strings.Contains(noticeName, "第一次审查意见") {
		return notice.FAWENRQ.AddDate(0, 4, 0) // 发文日期 + 4个月
	}

	if strings.Contains(noticeName, "第二次审查意见") ||
		strings.Contains(noticeName, "第三次审查意见") ||
		strings.Contains(noticeName, "第四次审查意见") ||
		strings.Contains(noticeName, "第N次审查意见") {
		return notice.FAWENRQ.AddDate(0, 2, 0) // 发文日期 + 2个月
	}

	if strings.Contains(noticeName, "补正") {
		return notice.FAWENRQ.AddDate(0, 2, 0) // 发文日期 + 2个月
	}

	if strings.Contains(noticeName, "驳回") {
		return notice.FAWENRQ.AddDate(0, 3, 0) // 发文日期 + 3个月
	}

	if strings.Contains(noticeName, "办理登记手续") {
		return notice.FAWENRQ.AddDate(0, 2, 0) // 发文日期 + 2个月
	}

	if strings.Contains(noticeName, "缴费") {
		return notice.FAWENRQ.AddDate(0, 2, 0) // 发文日期 + 2个月
	}

	// 其他通知书：发文日期 + 30天
	return notice.FAWENRQ.AddDate(0, 0, 30)
}

// checkReminderExists 检查是否已存在相同的提醒
func (rg *ReminderGenerator) checkReminderExists(shenqingbh string, ruleID uint) (bool, error) {
	var count int64
	err := rg.db.Model(&model.UnifiedReminderRecord{}).
		Where("shenqingbh = ? AND rule_id = ?", shenqingbh, ruleID).
		Count(&count).Error
	return count > 0, err
}

// generateSubject 生成提醒主题
func (rg *ReminderGenerator) generateSubject(notice *model.PatentNotice, rule model.UnifiedReminderRule) string {
	switch rule.ReminderType {
	case model.ReminderTypeFee:
		return fmt.Sprintf("专利缴费提醒 - %s", notice.SHENQINGBH)
	case model.ReminderTypeNotice:
		return fmt.Sprintf("通知书提醒 - %s", notice.SHENQINGBH)
	default:
		return fmt.Sprintf("专利提醒 - %s", notice.SHENQINGBH)
	}
}

// generateContent 生成提醒内容
func (rg *ReminderGenerator) generateContent(notice *model.PatentNotice, rule model.UnifiedReminderRule) string {
	content := fmt.Sprintf("申请号: %s\n", notice.SHENQINGBH)
	content += fmt.Sprintf("发明名称: %s\n", notice.FAMINGMC)
	content += fmt.Sprintf("通知书名称: %s\n", notice.TONGZHISMC)
	content += fmt.Sprintf("通知书编号: %s\n", notice.TONGZHISBH)

	if notice.FAWENRQ != nil {
		content += fmt.Sprintf("发文日期: %s\n", notice.FAWENRQ.Format("2006-01-02"))
	}

	// 计算并显示截止日期
	dueDate, _ := rg.calculateDates(notice, rule)
	if dueDate != nil {
		content += fmt.Sprintf("截止日期: %s\n", dueDate.Format("2006-01-02"))

		// 计算剩余天数
		now := time.Now()
		daysLeft := int(dueDate.Sub(now).Hours() / 24)
		if daysLeft > 0 {
			content += fmt.Sprintf("剩余天数: %d天\n", daysLeft)
		} else if daysLeft == 0 {
			content += "⚠️ 今天是截止日期！\n"
		} else {
			content += fmt.Sprintf("⚠️ 已逾期 %d天！\n", -daysLeft)
		}
	}

	content += fmt.Sprintf("提醒类型: %s\n", rule.RuleName)
	content += fmt.Sprintf("优先级: %s\n", rule.Priority)
	content += fmt.Sprintf("描述: %s", rule.Description)

	return content
}

// contains 检查字符串是否包含子字符串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			containsSubstring(s, substr))))
}

// containsSubstring 检查字符串中间是否包含子字符串
func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
