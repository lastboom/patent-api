package service

import (
	"fmt"
	"log"
	"patent-api/api/dao"
	"patent-api/internal/model"
	"time"

	"gorm.io/gorm"
)

// NoticeReminderService 通知书提醒服务
type NoticeReminderService struct {
	db                  *gorm.DB
	noticeReminderDAO   *dao.NoticeReminderDAO
	notificationService *NotificationService
	noticeDAO           *dao.NoticeDAO
}

// NewNoticeReminderService 创建通知书提醒服务实例
func NewNoticeReminderService(db *gorm.DB) *NoticeReminderService {
	return &NoticeReminderService{
		db:                  db,
		noticeReminderDAO:   dao.NewNoticeReminderDAO(db),
		notificationService: NewNotificationService(db),
		noticeDAO:           dao.NewNoticeDAO(db),
	}
}

// NoticeReminderRequest 通知书提醒请求
type NoticeReminderRequest struct {
	NoticeCode string     `json:"notice_code" binding:"required"` // 通知书编码
	NoticeName string     `json:"notice_name" binding:"required"` // 通知书名称
	SHENQINGBH string     `json:"shenqingbh" binding:"required"`  // 申请号
	FAMINGMC   string     `json:"famingmc"`                       // 发明名称
	FAWENRQ    *time.Time `json:"fawenrq"`                        // 发文日期
	SHENQINGR  *time.Time `json:"shenqingr"`                      // 申请日期
	DAFURQ     *time.Time `json:"dafurq"`                         // 答复日期
	Recipient  string     `json:"recipient" binding:"required"`   // 接收人
	Priority   string     `json:"priority"`                       // 优先级
}

// NoticeReminderResponse 通知书提醒响应
type NoticeReminderResponse struct {
	ID           uint       `json:"id"`
	NoticeCode   string     `json:"notice_code"`
	NoticeName   string     `json:"notice_name"`
	SHENQINGBH   string     `json:"shenqingbh"`
	ReminderType string     `json:"reminder_type"`
	ReminderDate *time.Time `json:"reminder_date"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
}

// CreateNoticeReminder 创建通知书提醒
func (s *NoticeReminderService) CreateNoticeReminder(req *NoticeReminderRequest) (*NoticeReminderResponse, error) {
	// 获取通知书提醒规则
	rule, err := s.noticeReminderDAO.GetRuleByNoticeCode(req.NoticeCode)
	if err != nil {
		return nil, fmt.Errorf("获取通知书提醒规则失败: %v", err)
	}

	if rule == nil {
		return nil, fmt.Errorf("未找到通知书编码 %s 的提醒规则", req.NoticeCode)
	}

	// 计算提醒日期
	reminderDate, err := s.calculateReminderDate(rule, req)
	if err != nil {
		return nil, fmt.Errorf("计算提醒日期失败: %v", err)
	}

	// 创建通知书提醒记录
	reminder := &model.NoticeReminderRule{
		NoticeCode:   req.NoticeCode,
		NoticeName:   req.NoticeName,
		ReminderType: rule.ReminderType,
		BaseMonths:   rule.BaseMonths,
		BaseDays:     rule.BaseDays,
		IsActive:     true,
		Priority:     rule.Priority,
		Description:  fmt.Sprintf("通知书提醒 - %s", req.NoticeName),
	}

	// 保存到数据库
	if err := s.noticeReminderDAO.CreateRule(reminder); err != nil {
		return nil, fmt.Errorf("保存通知书提醒记录失败: %v", err)
	}

	// 创建通知
	if err := s.createNotification(req, rule, reminderDate); err != nil {
		log.Printf("创建通知失败: %v", err)
		// 不影响主流程，只记录错误
	}

	return &NoticeReminderResponse{
		ID:           reminder.ID,
		NoticeCode:   reminder.NoticeCode,
		NoticeName:   reminder.NoticeName,
		SHENQINGBH:   req.SHENQINGBH,
		ReminderType: string(reminder.ReminderType),
		ReminderDate: reminderDate,
		Status:       "created",
		CreatedAt:    reminder.CreatedAt,
	}, nil
}

// calculateReminderDate 计算提醒日期
func (s *NoticeReminderService) calculateReminderDate(rule *model.NoticeReminderRule, req *NoticeReminderRequest) (*time.Time, error) {
	var baseDate time.Time

	switch rule.ReminderType {
	case model.NoticeReminderTypeForward:
		// 转发提醒：立即提醒
		now := time.Now()
		return &now, nil

	case model.NoticeReminderTypeTime:
		// 时间提醒：发文日+2个月
		if req.FAWENRQ == nil {
			return nil, fmt.Errorf("时间提醒需要发文日期")
		}
		baseDate = *req.FAWENRQ
		reminderDate := baseDate.AddDate(0, rule.BaseMonths, rule.BaseDays)
		return &reminderDate, nil

	case model.NoticeReminderTypeInform:
		// 转发告知：立即告知
		now := time.Now()
		return &now, nil

	default:
		return nil, fmt.Errorf("不支持的提醒类型: %s", rule.ReminderType)
	}
}

// createNotification 创建通知
func (s *NoticeReminderService) createNotification(req *NoticeReminderRequest, rule *model.NoticeReminderRule, reminderDate *time.Time) error {
	// 根据提醒类型确定通知优先级
	priority := model.NotificationPriorityNormal
	switch rule.ReminderType {
	case model.NoticeReminderTypeForward:
		priority = model.NotificationPriorityHigh
	case model.NoticeReminderTypeTime:
		priority = model.NotificationPriorityUrgent
	case model.NoticeReminderTypeInform:
		priority = model.NotificationPriorityNormal
	}

	// 构建通知内容
	subject := fmt.Sprintf("通知书提醒 - %s", req.NoticeName)
	content := fmt.Sprintf(`
通知书提醒通知

通知书类型：%s
申请号：%s
发明名称：%s
提醒类型：%s
提醒日期：%s

请及时处理相关事务。
`, req.NoticeName, req.SHENQINGBH, req.FAMINGMC, rule.ReminderType, reminderDate.Format("2006-01-02"))

	// 创建通知请求
	notificationReq := &CreateNotificationRequest{
		SHENQINGBH:    req.SHENQINGBH,
		Type:          model.NotificationTypeSystem, // 默认使用系统通知
		Priority:      priority,
		Recipient:     req.Recipient,
		Subject:       subject,
		Content:       content,
		ScheduledTime: reminderDate,
		Metadata: map[string]interface{}{
			"notice_code":   req.NoticeCode,
			"notice_name":   req.NoticeName,
			"reminder_type": string(rule.ReminderType),
		},
	}

	// 创建通知
	_, err := s.notificationService.CreateNotification(notificationReq)
	return err
}

// GetNoticeReminderRules 获取通知书提醒规则列表
func (s *NoticeReminderService) GetNoticeReminderRules() ([]model.NoticeReminderRule, error) {
	return s.noticeReminderDAO.GetAllRules()
}

// UpdateNoticeReminderRule 更新通知书提醒规则
func (s *NoticeReminderService) UpdateNoticeReminderRule(rule *model.NoticeReminderRule) error {
	return s.noticeReminderDAO.UpdateRule(rule)
}

// DeleteNoticeReminderRule 删除通知书提醒规则
func (s *NoticeReminderService) DeleteNoticeReminderRule(id uint) error {
	return s.noticeReminderDAO.DeleteRule(id)
}

// GetNoticeReminderRuleByID 根据ID获取通知书提醒规则
func (s *NoticeReminderService) GetNoticeReminderRuleByID(id uint) (*model.NoticeReminderRule, error) {
	return s.noticeReminderDAO.GetRuleByID(id)
}

// GetNoticeReminderStats 获取通知书提醒统计
func (s *NoticeReminderService) GetNoticeReminderStats() (map[string]interface{}, error) {
	return s.noticeReminderDAO.GetRulesStats()
}

// SearchNoticeReminderRules 搜索通知书提醒规则
func (s *NoticeReminderService) SearchNoticeReminderRules(keyword string, reminderType model.NoticeReminderType, isActive *bool) ([]model.NoticeReminderRule, error) {
	return s.noticeReminderDAO.SearchRules(keyword, reminderType, isActive)
}

// GetRulesByReminderType 根据提醒类型获取规则
func (s *NoticeReminderService) GetRulesByReminderType(reminderType model.NoticeReminderType) ([]model.NoticeReminderRule, error) {
	return s.noticeReminderDAO.GetRulesByReminderType(reminderType)
}

// GetRulesByPriority 根据优先级获取规则
func (s *NoticeReminderService) GetRulesByPriority(priority int) ([]model.NoticeReminderRule, error) {
	return s.noticeReminderDAO.GetRulesByPriority(priority)
}

// ProcessNoticeReminders 处理通知书提醒
func (s *NoticeReminderService) ProcessNoticeReminders() error {
	log.Printf("🔄 开始处理通知书提醒...")

	// 获取所有活跃的通知书提醒规则
	rules, err := s.noticeReminderDAO.GetActiveRules()
	if err != nil {
		return fmt.Errorf("获取活跃提醒规则失败: %v", err)
	}

	processedCount := 0
	errorCount := 0

	for _, rule := range rules {
		// 查找需要提醒的通知书
		notices, err := s.findNoticesForReminder(&rule)
		if err != nil {
			log.Printf("⚠️ 查找通知书失败 (规则ID: %d): %v", rule.ID, err)
			errorCount++
			continue
		}

		for _, notice := range notices {
			if err := s.processNoticeReminder(&rule, notice); err != nil {
				log.Printf("⚠️ 处理通知书提醒失败 (通知书ID: %d): %v", notice.ID, err)
				errorCount++
			} else {
				processedCount++
			}
		}
	}

	log.Printf("✅ 通知书提醒处理完成 - 成功: %d, 失败: %d", processedCount, errorCount)
	return nil
}

// findNoticesForReminder 查找需要提醒的通知书
func (s *NoticeReminderService) findNoticesForReminder(rule *model.NoticeReminderRule) ([]model.PatentNotice, error) {
	var notices []model.PatentNotice

	// 根据提醒类型查找相应的通知书
	switch rule.ReminderType {
	case model.NoticeReminderTypeForward, model.NoticeReminderTypeInform:
		// 转发提醒和转发告知：查找最近的通知书
		err := s.db.Where("tongzhisdm = ? AND created_at >= ?",
			rule.NoticeCode, time.Now().AddDate(0, 0, -7)).Find(&notices).Error
		return notices, err

	case model.NoticeReminderTypeTime:
		// 时间提醒：查找需要时间提醒的通知书
		err := s.db.Where("tongzhisdm = ? AND fawenrq IS NOT NULL",
			rule.NoticeCode).Find(&notices).Error
		return notices, err

	default:
		return nil, fmt.Errorf("不支持的提醒类型: %s", rule.ReminderType)
	}
}

// processNoticeReminder 处理单个通知书提醒
func (s *NoticeReminderService) processNoticeReminder(rule *model.NoticeReminderRule, notice model.PatentNotice) error {
	// 检查是否已经创建过提醒
	existingReminder, err := s.noticeReminderDAO.GetReminderByNoticeAndRule(notice.ID, rule.ID)
	if err == nil && existingReminder != nil {
		// 已经创建过提醒，跳过
		return nil
	}

	// 创建提醒请求
	req := &NoticeReminderRequest{
		NoticeCode: rule.NoticeCode,
		NoticeName: rule.NoticeName,
		SHENQINGBH: notice.SHENQINGBH,
		FAMINGMC:   notice.FAMINGMC,
		FAWENRQ:    notice.FAWENRQ,
		SHENQINGR:  notice.SHENQINGR,
		DAFURQ:     notice.DAFURQ,
		Recipient:  "system", // 默认系统接收
		Priority:   "normal",
	}

	// 创建提醒
	_, err = s.CreateNoticeReminder(req)
	return err
}

// InitializeDefaultRules 初始化默认通知书提醒规则
func (s *NoticeReminderService) InitializeDefaultRules() error {
	defaultRules := []model.NoticeReminderRule{
		{NoticeCode: "200101", NoticeName: "专利申请受理通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200021", NoticeName: "费用减缴审批通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "200602", NoticeName: "办理登记手续通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2},
		{NoticeCode: "200028", NoticeName: "手续合格通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "200701", NoticeName: "缴费通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "210401", NoticeName: "第一次审查意见通知书 发明", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 3},
		{NoticeCode: "400002", NoticeName: "实用新型专利证书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
		{NoticeCode: "210304", NoticeName: "发明专利申请初步审查合格通知书", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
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
		{NoticeCode: "400001", NoticeName: "发明专利证书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1},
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

	for _, rule := range defaultRules {
		rule.Description = fmt.Sprintf("通知书提醒规则 - %s", rule.NoticeName)
		if err := s.noticeReminderDAO.CreateRule(&rule); err != nil {
			log.Printf("⚠️ 创建默认规则失败 (编码: %s): %v", rule.NoticeCode, err)
		}
	}

	log.Printf("✅ 默认通知书提醒规则初始化完成")
	return nil
}
