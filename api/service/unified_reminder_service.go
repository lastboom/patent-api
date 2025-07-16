package service

import (
	"encoding/json"
	"fmt"
	"log"
	"patent-api/api/dao"
	"patent-api/internal/model"
	"strings"
	"time"
)

// UnifiedReminderService 统一提醒服务
type UnifiedReminderService struct {
	reminderDAO     *dao.UnifiedReminderDAO
	notificationDAO *dao.NotificationDAO
	patentNoticeDAO *dao.NoticeDAO
	feeScheduleDAO  *dao.FeeScheduleDAO
}

// NewUnifiedReminderService 创建统一提醒服务实例
func NewUnifiedReminderService(
	reminderDAO *dao.UnifiedReminderDAO,
	notificationDAO *dao.NotificationDAO,
	patentNoticeDAO *dao.NoticeDAO,
	feeScheduleDAO *dao.FeeScheduleDAO,
) *UnifiedReminderService {
	return &UnifiedReminderService{
		reminderDAO:     reminderDAO,
		notificationDAO: notificationDAO,
		patentNoticeDAO: patentNoticeDAO,
		feeScheduleDAO:  feeScheduleDAO,
	}
}

// CreateRule 创建提醒规则
func (s *UnifiedReminderService) CreateRule(rule *model.UnifiedReminderRule) error {
	// 验证规则代码唯一性
	existingRule, err := s.reminderDAO.GetRuleByCode(rule.RuleCode)
	if err != nil {
		return fmt.Errorf("检查规则代码失败: %v", err)
	}
	if existingRule != nil {
		return fmt.Errorf("规则代码 %s 已存在", rule.RuleCode)
	}

	// 设置默认值
	if rule.Priority == "" {
		rule.Priority = model.ReminderPriorityNormal
	}
	if rule.AdvanceDays == 0 {
		rule.AdvanceDays = 7
	}

	return s.reminderDAO.CreateRule(rule)
}

// GetRuleByID 根据ID获取提醒规则
func (s *UnifiedReminderService) GetRuleByID(id uint) (*model.UnifiedReminderRule, error) {
	return s.reminderDAO.GetRuleByID(id)
}

// GetAllRules 获取所有提醒规则
func (s *UnifiedReminderService) GetAllRules() ([]model.UnifiedReminderRule, error) {
	return s.reminderDAO.GetAllRules()
}

// GetActiveRules 获取活跃的提醒规则
func (s *UnifiedReminderService) GetActiveRules() ([]model.UnifiedReminderRule, error) {
	return s.reminderDAO.GetActiveRules()
}

// GetRulesByType 根据提醒类型获取规则
func (s *UnifiedReminderService) GetRulesByType(reminderType model.ReminderType) ([]model.UnifiedReminderRule, error) {
	return s.reminderDAO.GetRulesByType(reminderType)
}

// UpdateRule 更新提醒规则
func (s *UnifiedReminderService) UpdateRule(rule *model.UnifiedReminderRule) error {
	// 验证规则是否存在
	existingRule, err := s.reminderDAO.GetRuleByID(rule.ID)
	if err != nil {
		return fmt.Errorf("获取规则失败: %v", err)
	}
	if existingRule == nil {
		return fmt.Errorf("规则不存在")
	}

	// 验证规则代码唯一性（排除自身）
	if rule.RuleCode != existingRule.RuleCode {
		duplicateRule, err := s.reminderDAO.GetRuleByCode(rule.RuleCode)
		if err != nil {
			return fmt.Errorf("检查规则代码失败: %v", err)
		}
		if duplicateRule != nil {
			return fmt.Errorf("规则代码 %s 已存在", rule.RuleCode)
		}
	}

	return s.reminderDAO.UpdateRule(rule)
}

// DeleteRule 删除提醒规则
func (s *UnifiedReminderService) DeleteRule(id uint) error {
	// 验证规则是否存在
	existingRule, err := s.reminderDAO.GetRuleByID(id)
	if err != nil {
		return fmt.Errorf("获取规则失败: %v", err)
	}
	if existingRule == nil {
		return fmt.Errorf("规则不存在")
	}

	return s.reminderDAO.DeleteRule(id)
}

// CreateReminder 创建提醒记录
func (s *UnifiedReminderService) CreateReminder(req *model.ReminderRequest) (*model.UnifiedReminderRecord, error) {
	reminder := &model.UnifiedReminderRecord{
		BatchID:      generateBatchID(),
		SHENQINGBH:   req.SHENQINGBH,
		ReminderType: req.ReminderType,
		Category:     req.Category,
		Priority:     req.Priority,
		Status:       model.ReminderStatusPending,
		Subject:      req.Subject,
		Content:      req.Content,
		DueDate:      req.DueDate,
		ReminderDate: req.ReminderDate,
		Metadata:     s.marshalMetadata(req.Metadata),
	}

	// 如果指定了规则代码，获取规则信息
	if req.RuleCode != "" {
		rule, err := s.reminderDAO.GetRuleByCode(req.RuleCode)
		if err != nil {
			return nil, fmt.Errorf("获取规则失败: %v", err)
		}
		if rule != nil {
			reminder.RuleID = rule.ID
			if reminder.Priority == "" {
				reminder.Priority = rule.Priority
			}
		}
	}

	// 设置默认优先级
	if reminder.Priority == "" {
		reminder.Priority = model.ReminderPriorityNormal
	}

	// 设置计划发送时间
	if req.ScheduledTime != nil {
		reminder.ScheduledTime = *req.ScheduledTime
	} else {
		reminder.ScheduledTime = time.Now()
	}

	// 创建提醒记录
	if err := s.reminderDAO.CreateReminder(reminder); err != nil {
		return nil, fmt.Errorf("创建提醒记录失败: %v", err)
	}

	return reminder, nil
}

// GetReminderByID 根据ID获取提醒记录
func (s *UnifiedReminderService) GetReminderByID(id uint) (*model.UnifiedReminderRecord, error) {
	return s.reminderDAO.GetReminderByID(id)
}

// GetRemindersByShenqingbh 根据申请号获取提醒记录
func (s *UnifiedReminderService) GetRemindersByShenqingbh(shenqingbh string) ([]model.UnifiedReminderRecord, error) {
	return s.reminderDAO.GetRemindersByShenqingbh(shenqingbh)
}

// GetReminderList 获取提醒记录列表
func (s *UnifiedReminderService) GetReminderList(query *model.ReminderListQuery) (*model.ReminderListResult, error) {
	// 设置默认分页参数
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	return s.reminderDAO.GetReminderList(query)
}

// UpdateReminderStatus 更新提醒记录状态
func (s *UnifiedReminderService) UpdateReminderStatus(id uint, status model.ReminderStatus) error {
	// 验证提醒记录是否存在
	reminder, err := s.reminderDAO.GetReminderByID(id)
	if err != nil {
		return fmt.Errorf("获取提醒记录失败: %v", err)
	}
	if reminder == nil {
		return fmt.Errorf("提醒记录不存在")
	}

	return s.reminderDAO.UpdateReminderStatus(id, status)
}

// DeleteReminder 删除提醒记录
func (s *UnifiedReminderService) DeleteReminder(id uint) error {
	// 验证提醒记录是否存在
	reminder, err := s.reminderDAO.GetReminderByID(id)
	if err != nil {
		return fmt.Errorf("获取提醒记录失败: %v", err)
	}
	if reminder == nil {
		return fmt.Errorf("提醒记录不存在")
	}

	return s.reminderDAO.DeleteReminder(id)
}

// ProcessPendingReminders 处理待处理的提醒记录
func (s *UnifiedReminderService) ProcessPendingReminders() error {
	// 获取待处理的提醒记录
	pendingReminders, err := s.reminderDAO.GetPendingReminders()
	if err != nil {
		return fmt.Errorf("获取待处理提醒记录失败: %v", err)
	}

	log.Printf("找到 %d 条待处理的提醒记录", len(pendingReminders))

	// 处理每条提醒记录
	for _, reminder := range pendingReminders {
		if err := s.processSingleReminder(&reminder); err != nil {
			log.Printf("处理提醒记录失败 (ID: %d): %v", reminder.ID, err)
			// 更新重试次数和错误信息
			s.reminderDAO.UpdateReminderRetryCount(reminder.ID, reminder.RetryCount+1, err.Error())
			continue
		}
	}

	return nil
}

// processSingleReminder 处理单个提醒记录
func (s *UnifiedReminderService) processSingleReminder(reminder *model.UnifiedReminderRecord) error {
	// 更新状态为活跃
	if err := s.reminderDAO.UpdateReminderStatus(reminder.ID, model.ReminderStatusActive); err != nil {
		return fmt.Errorf("更新提醒状态失败: %v", err)
	}

	// 获取通知类型列表
	notificationTypes := s.getNotificationTypes(reminder)

	// 创建通知记录
	notification := &model.NotificationRecord{
		Type:      "reminder",
		Subject:   reminder.Subject,
		Content:   reminder.Content,
		Priority:  model.NotificationPriority(reminder.Priority),
		Status:    model.NotificationStatusPending,
		Recipient: reminder.SHENQINGBH, // 使用申请号作为接收者ID
		Metadata:  reminder.Metadata,
		CreatedAt: time.Now(),
	}

	// 创建通知记录
	if err := s.notificationDAO.CreateNotification(notification); err != nil {
		return fmt.Errorf("创建通知记录失败: %v", err)
	}

	// 发送通知
	successCount := 0
	for _, notificationType := range notificationTypes {
		if err := s.sendNotification(notification, notificationType); err != nil {
			log.Printf("发送 %s 通知失败: %v", notificationType, err)
			continue
		}
		successCount++
	}

	// 更新提醒状态
	if successCount > 0 {
		if err := s.reminderDAO.UpdateReminderStatus(reminder.ID, model.ReminderStatusSent); err != nil {
			return fmt.Errorf("更新提醒状态失败: %v", err)
		}
	} else {
		if err := s.reminderDAO.UpdateReminderStatus(reminder.ID, model.ReminderStatusPending); err != nil {
			return fmt.Errorf("更新提醒状态失败: %v", err)
		}
		return fmt.Errorf("所有通知发送失败")
	}

	return nil
}

// getNotificationTypes 获取通知类型列表
func (s *UnifiedReminderService) getNotificationTypes(reminder *model.UnifiedReminderRecord) []string {
	if reminder.Rule != nil && reminder.Rule.NotificationTypes != "" {
		return strings.Split(reminder.Rule.NotificationTypes, ",")
	}

	// 默认通知类型
	switch reminder.Priority {
	case model.ReminderPriorityCritical, model.ReminderPriorityUrgent:
		return []string{"email", "sms", "wechat", "system"}
	case model.ReminderPriorityHigh:
		return []string{"email", "sms", "system"}
	case model.ReminderPriorityNormal:
		return []string{"email", "system"}
	default:
		return []string{"system"}
	}
}

// sendNotification 发送通知
func (s *UnifiedReminderService) sendNotification(notification *model.NotificationRecord, notificationType string) error {
	// 这里应该调用具体的通知发送服务
	// 目前只是模拟发送成功
	log.Printf("发送 %s 通知: %s", notificationType, notification.Subject)
	return nil
}

// GenerateFeeReminders 生成缴费提醒
func (s *UnifiedReminderService) GenerateFeeReminders() error {
	// 获取缴费提醒规则
	rules, err := s.reminderDAO.GetRulesByType(model.ReminderTypeFee)
	if err != nil {
		return fmt.Errorf("获取缴费提醒规则失败: %v", err)
	}

	// 获取所有缴费计划
	feeSchedules, err := s.feeScheduleDAO.GetActiveFeeSchedules()
	if err != nil {
		return fmt.Errorf("获取缴费计划失败: %v", err)
	}

	// 为每个缴费计划生成提醒
	for _, feeSchedule := range feeSchedules {
		for _, rule := range rules {
			if err := s.generateFeeReminder(feeSchedule, &rule); err != nil {
				log.Printf("生成缴费提醒失败 (申请号: %s, 规则: %s): %v",
					feeSchedule.SHENQINGBH, rule.RuleCode, err)
				continue
			}
		}
	}

	return nil
}

// generateFeeReminder 生成单个缴费提醒
func (s *UnifiedReminderService) generateFeeReminder(feeSchedule *model.PatentFeeSchedule, rule *model.UnifiedReminderRule) error {
	// 计算提醒日期
	dueDate := feeSchedule.NextFeeDueDate
	reminderDate := dueDate.AddDate(0, 0, -rule.AdvanceDays)

	// 检查是否已经生成过提醒
	existingReminders, err := s.reminderDAO.GetRemindersByShenqingbh(feeSchedule.SHENQINGBH)
	if err != nil {
		return fmt.Errorf("检查现有提醒失败: %v", err)
	}

	// 检查是否已存在相同规则的提醒
	for _, existing := range existingReminders {
		if existing.RuleID == rule.ID && existing.Category == rule.Category {
			return nil // 已存在，跳过
		}
	}

	// 创建提醒请求
	req := &model.ReminderRequest{
		SHENQINGBH:   feeSchedule.SHENQINGBH,
		ReminderType: model.ReminderTypeFee,
		Category:     rule.Category,
		RuleCode:     rule.RuleCode,
		Priority:     rule.Priority,
		Subject:      fmt.Sprintf("专利缴费提醒 - %s", rule.RuleName),
		Content: fmt.Sprintf("申请号 %s 的 %s 将于 %s 到期，请及时缴费。",
			feeSchedule.SHENQINGBH, rule.RuleName, dueDate.Format("2006-01-02")),
		DueDate:       &dueDate,
		ReminderDate:  &reminderDate,
		ScheduledTime: &reminderDate,
		Metadata: map[string]interface{}{
			"fee_schedule_id": feeSchedule.ID,
			"patent_type":     feeSchedule.PatentType,
			"next_fee_amount": feeSchedule.NextFeeAmount,
		},
	}

	// 创建提醒记录
	_, err = s.CreateReminder(req)
	return err
}

// GenerateNoticeReminders 生成通知书提醒
func (s *UnifiedReminderService) GenerateNoticeReminders() error {
	// 获取通知书提醒规则
	rules, err := s.reminderDAO.GetRulesByType(model.ReminderTypeNotice)
	if err != nil {
		return fmt.Errorf("获取通知书提醒规则失败: %v", err)
	}

	// 获取所有通知书
	notices, err := s.patentNoticeDAO.GetAllNotices()
	if err != nil {
		return fmt.Errorf("获取通知书失败: %v", err)
	}

	// 为每个通知书生成提醒
	for _, notice := range notices {
		for _, rule := range rules {
			if err := s.generateNoticeReminder(&notice, &rule); err != nil {
				log.Printf("生成通知书提醒失败 (申请号: %s, 规则: %s): %v",
					notice.SHENQINGBH, rule.RuleCode, err)
				continue
			}
		}
	}

	return nil
}

// generateNoticeReminder 生成单个通知书提醒
func (s *UnifiedReminderService) generateNoticeReminder(notice *model.PatentNotice, rule *model.UnifiedReminderRule) error {
	// 检查通知书类型是否匹配规则
	if !s.isNoticeTypeMatch(notice, rule) {
		return nil // 类型不匹配，跳过
	}

	// 计算提醒日期
	var dueDate *time.Time
	var reminderDate *time.Time

	if notice.DAFURQ != nil {
		dueDate = notice.DAFURQ
		reminderDateValue := notice.DAFURQ.AddDate(0, 0, -rule.AdvanceDays)
		reminderDate = &reminderDateValue
	} else if notice.SHENQINGR != nil {
		// 如果没有答复日期，使用申请日期加上默认期限
		dueDateValue := notice.SHENQINGR.AddDate(0, 0, 30) // 默认30天期限
		dueDate = &dueDateValue
		reminderDateValue := dueDateValue.AddDate(0, 0, -rule.AdvanceDays)
		reminderDate = &reminderDateValue
	} else {
		return fmt.Errorf("通知书缺少日期信息")
	}

	// 检查是否已经生成过提醒
	existingReminders, err := s.reminderDAO.GetRemindersByShenqingbh(notice.SHENQINGBH)
	if err != nil {
		return fmt.Errorf("检查现有提醒失败: %v", err)
	}

	// 检查是否已存在相同规则的提醒
	for _, existing := range existingReminders {
		if existing.RuleID == rule.ID && existing.Category == rule.Category {
			return nil // 已存在，跳过
		}
	}

	// 创建提醒请求
	req := &model.ReminderRequest{
		SHENQINGBH:   notice.SHENQINGBH,
		ReminderType: model.ReminderTypeNotice,
		Category:     rule.Category,
		RuleCode:     rule.RuleCode,
		Priority:     rule.Priority,
		Subject:      fmt.Sprintf("通知书提醒 - %s", rule.RuleName),
		Content: fmt.Sprintf("申请号 %s 收到 %s，%s 将于 %s 到期，请及时处理。",
			notice.SHENQINGBH, notice.TONGZHISMC, rule.RuleName, dueDate.Format("2006-01-02")),
		DueDate:       dueDate,
		ReminderDate:  reminderDate,
		ScheduledTime: reminderDate,
		Metadata: map[string]interface{}{
			"notice_code": notice.TONGZHISDM,
			"notice_name": notice.TONGZHISMC,
			"notice_type": notice.TONGZHISMC,
		},
	}

	// 创建提醒记录
	_, err = s.CreateReminder(req)
	return err
}

// isNoticeTypeMatch 检查通知书类型是否匹配规则
func (s *UnifiedReminderService) isNoticeTypeMatch(notice *model.PatentNotice, rule *model.UnifiedReminderRule) bool {
	// 根据规则分类判断通知书类型
	switch rule.Category {
	case model.ReminderCategoryResponse:
		// 需要答复的通知书
		return strings.Contains(notice.TONGZHISMC, "审查意见") ||
			strings.Contains(notice.TONGZHISMC, "补正") ||
			strings.Contains(notice.TONGZHISMC, "驳回")
	case model.ReminderCategoryForward:
		// 转发类通知书
		return strings.Contains(notice.TONGZHISMC, "转发") ||
			strings.Contains(notice.TONGZHISMC, "转送")
	case model.ReminderCategoryInform:
		// 告知类通知书
		return strings.Contains(notice.TONGZHISMC, "告知") ||
			strings.Contains(notice.TONGZHISMC, "通知")
	case model.ReminderCategoryTimeSensitive:
		// 时效性通知书
		return strings.Contains(notice.TONGZHISMC, "期限") ||
			strings.Contains(notice.TONGZHISMC, "时间")
	default:
		return true // 默认匹配所有类型
	}
}

// InitializeDefaultRules 初始化默认规则
func (s *UnifiedReminderService) InitializeDefaultRules() error {
	return s.reminderDAO.InitializeDefaultRules()
}

// marshalMetadata 序列化元数据
func (s *UnifiedReminderService) marshalMetadata(metadata map[string]interface{}) string {
	if metadata == nil {
		return ""
	}

	data, err := json.Marshal(metadata)
	if err != nil {
		return ""
	}
	return string(data)
}

// generateBatchID 生成批次ID
func generateBatchID() string {
	return fmt.Sprintf("batch_%d", time.Now().UnixNano())
}
