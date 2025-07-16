package model

import (
	"time"
)

// ReminderType 提醒类型
type ReminderType string

const (
	ReminderTypeFee    ReminderType = "fee"    // 缴费提醒
	ReminderTypeNotice ReminderType = "notice" // 通知书提醒
)

// ReminderCategory 提醒分类
type ReminderCategory string

const (
	// 缴费提醒分类
	ReminderCategoryAnnualFee      ReminderCategory = "annual_fee"      // 年费
	ReminderCategoryMaintenanceFee ReminderCategory = "maintenance_fee" // 维持费
	ReminderCategoryLateFee        ReminderCategory = "late_fee"        // 滞纳金
	ReminderCategoryRestorationFee ReminderCategory = "restoration_fee" // 恢复费
	ReminderCategoryApplicationFee ReminderCategory = "application_fee" // 申请费

	// 通知书提醒分类
	ReminderCategoryResponse      ReminderCategory = "response"       // 答复提醒
	ReminderCategoryForward       ReminderCategory = "forward"        // 转发提醒
	ReminderCategoryInform        ReminderCategory = "inform"         // 告知提醒
	ReminderCategoryTimeSensitive ReminderCategory = "time_sensitive" // 时效性提醒
)

// ReminderPriority 提醒优先级
type ReminderPriority string

const (
	ReminderPriorityLow      ReminderPriority = "low"      // 低优先级
	ReminderPriorityNormal   ReminderPriority = "normal"   // 普通优先级
	ReminderPriorityHigh     ReminderPriority = "high"     // 高优先级
	ReminderPriorityUrgent   ReminderPriority = "urgent"   // 紧急优先级
	ReminderPriorityCritical ReminderPriority = "critical" // 危急优先级
)

// ReminderStatus 提醒状态
type ReminderStatus string

const (
	ReminderStatusPending   ReminderStatus = "pending"   // 待处理
	ReminderStatusActive    ReminderStatus = "active"    // 活跃
	ReminderStatusSent      ReminderStatus = "sent"      // 已发送
	ReminderStatusRead      ReminderStatus = "read"      // 已读
	ReminderStatusExpired   ReminderStatus = "expired"   // 已过期
	ReminderStatusCancelled ReminderStatus = "cancelled" // 已取消
)

// UnifiedReminderRule 统一提醒规则
type UnifiedReminderRule struct {
	ID                uint             `gorm:"primaryKey;autoIncrement" json:"id"`
	RuleName          string           `gorm:"column:rule_name;size:100;not null;comment:规则名称" json:"rule_name"`
	RuleCode          string           `gorm:"column:rule_code;size:50;uniqueIndex;not null;comment:规则代码" json:"rule_code"`
	ReminderType      ReminderType     `gorm:"column:reminder_type;size:20;not null;comment:提醒类型" json:"reminder_type"`
	Category          ReminderCategory `gorm:"column:category;size:30;not null;comment:提醒分类" json:"category"`
	TriggerCondition  string           `gorm:"column:trigger_condition;type:json;comment:触发条件" json:"trigger_condition"`
	AdvanceDays       int              `gorm:"column:advance_days;default:7;comment:提前天数" json:"advance_days"`
	Priority          ReminderPriority `gorm:"column:priority;size:20;default:'normal';comment:优先级" json:"priority"`
	NotificationTypes string           `gorm:"column:notification_types;size:200;comment:通知类型列表" json:"notification_types"`
	TemplateID        uint             `gorm:"column:template_id;comment:通知模板ID" json:"template_id"`
	IsActive          bool             `gorm:"column:is_active;default:true;comment:是否启用" json:"is_active"`
	Description       string           `gorm:"column:description;type:text;comment:规则描述" json:"description"`
	CreatedBy         string           `gorm:"column:created_by;size:50;comment:创建人" json:"created_by"`
	CreatedAt         time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}

func (UnifiedReminderRule) TableName() string {
	return "unified_reminder_rules"
}

// UnifiedReminderRecord 统一提醒记录
type UnifiedReminderRecord struct {
	ID            uint             `gorm:"primaryKey;autoIncrement" json:"id"`
	BatchID       string           `gorm:"column:batch_id;size:50;index;comment:批次ID" json:"batch_id"`
	RuleID        uint             `gorm:"column:rule_id;comment:规则ID" json:"rule_id"`
	SHENQINGBH    string           `gorm:"column:shenqingbh;index;size:100;comment:申请号" json:"shenqingbh"`
	ReminderType  ReminderType     `gorm:"column:reminder_type;size:20;not null;comment:提醒类型" json:"reminder_type"`
	Category      ReminderCategory `gorm:"column:category;size:30;not null;comment:提醒分类" json:"category"`
	Priority      ReminderPriority `gorm:"column:priority;size:20;default:'normal';comment:优先级" json:"priority"`
	Status        ReminderStatus   `gorm:"column:status;size:20;default:'pending';comment:提醒状态" json:"status"`
	Subject       string           `gorm:"column:subject;size:200;comment:提醒主题" json:"subject"`
	Content       string           `gorm:"column:content;type:text;not null;comment:提醒内容" json:"content"`
	DueDate       *time.Time       `gorm:"column:due_date;comment:截止日期" json:"due_date"`
	ReminderDate  *time.Time       `gorm:"column:reminder_date;comment:提醒日期" json:"reminder_date"`
	ScheduledTime time.Time        `gorm:"column:scheduled_time;comment:计划发送时间" json:"scheduled_time"`
	SentTime      *time.Time       `gorm:"column:sent_time;comment:实际发送时间" json:"sent_time"`
	ReadTime      *time.Time       `gorm:"column:read_time;comment:阅读时间" json:"read_time"`
	RetryCount    int              `gorm:"column:retry_count;default:0;comment:重试次数" json:"retry_count"`
	ErrorMessage  string           `gorm:"column:error_message;type:text;comment:错误信息" json:"error_message"`
	Metadata      string           `gorm:"column:metadata;type:json;comment:元数据" json:"metadata"`
	CreatedAt     time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time        `gorm:"autoUpdateTime" json:"updated_at"`

	// 关联数据
	Rule *UnifiedReminderRule `gorm:"foreignKey:RuleID" json:"rule,omitempty"`
}

func (UnifiedReminderRecord) TableName() string {
	return "unified_reminder_records"
}

// ReminderRequest 创建提醒请求
type ReminderRequest struct {
	SHENQINGBH    string                 `json:"shenqingbh" binding:"required"`
	ReminderType  ReminderType           `json:"reminder_type" binding:"required"`
	Category      ReminderCategory       `json:"category" binding:"required"`
	RuleCode      string                 `json:"rule_code"`
	Priority      ReminderPriority       `json:"priority"`
	Subject       string                 `json:"subject"`
	Content       string                 `json:"content"`
	DueDate       *time.Time             `json:"due_date"`
	ReminderDate  *time.Time             `json:"reminder_date"`
	ScheduledTime *time.Time             `json:"scheduled_time"`
	Metadata      map[string]interface{} `json:"metadata"`
}

// ReminderResponse 提醒响应
type ReminderResponse struct {
	ID           uint             `json:"id"`
	SHENQINGBH   string           `json:"shenqingbh"`
	ReminderType ReminderType     `json:"reminder_type"`
	Category     ReminderCategory `json:"category"`
	Priority     ReminderPriority `json:"priority"`
	Status       ReminderStatus   `json:"status"`
	Subject      string           `json:"subject"`
	DueDate      *time.Time       `json:"due_date"`
	ReminderDate *time.Time       `json:"reminder_date"`
	CreatedAt    time.Time        `json:"created_at"`
}

// ReminderStats 提醒统计
type ReminderStats struct {
	TotalReminders   int64                      `json:"total_reminders"`
	PendingReminders int64                      `json:"pending_reminders"`
	ActiveReminders  int64                      `json:"active_reminders"`
	SentReminders    int64                      `json:"sent_reminders"`
	ExpiredReminders int64                      `json:"expired_reminders"`
	ByType           map[ReminderType]int64     `json:"by_type"`
	ByCategory       map[string]int64           `json:"by_category"`
	ByPriority       map[ReminderPriority]int64 `json:"by_priority"`
	ByStatus         map[ReminderStatus]int64   `json:"by_status"`
	Recent24Hours    int64                      `json:"recent_24_hours"`
	RecentWeek       int64                      `json:"recent_week"`
}

// ReminderListQuery 提醒列表查询
type ReminderListQuery struct {
	Page         int              `json:"page"`
	PageSize     int              `json:"page_size"`
	SHENQINGBH   string           `json:"shenqingbh"`
	ReminderType ReminderType     `json:"reminder_type"`
	Category     ReminderCategory `json:"category"`
	Priority     ReminderPriority `json:"priority"`
	Status       ReminderStatus   `json:"status"`
	StartDate    *time.Time       `json:"start_date"`
	EndDate      *time.Time       `json:"end_date"`
	BatchID      string           `json:"batch_id"`
}

// ReminderListResult 提醒列表结果
type ReminderListResult struct {
	List  []UnifiedReminderRecord `json:"list"`
	Total int64                   `json:"total"`
	Stats ReminderStats           `json:"stats"`
}
