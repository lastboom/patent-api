package model

import (
	"time"
)

// PatentType 专利类型
type PatentType string

const (
	PatentTypeInvention    PatentType = "发明专利"   // 发明专利，保护期20年
	PatentTypeUtilityModel PatentType = "实用新型专利" // 实用新型专利，保护期10年
	PatentTypeDesign       PatentType = "外观设计专利" // 外观设计专利，保护期15年
)

// FeeType 费用类型
type FeeType string

const (
	FeeTypeAnnual         FeeType = "年费"
	FeeTypeMaintenanceFee FeeType = "维持费"
	FeeTypeLateFee        FeeType = "滞纳金"
	FeeTypeRestorationFee FeeType = "恢复费"
)

// FeeStatus 缴费状态
type FeeStatus string

const (
	FeeStatusPending FeeStatus = "待缴费"
	FeeStatusPaid    FeeStatus = "已缴费"
	FeeStatusOverdue FeeStatus = "逾期"
	FeeStatusExpired FeeStatus = "失效"
)

// NotificationType 通知类型
type NotificationType string

const (
	NotificationTypeEmail    NotificationType = "email"    // 邮件通知
	NotificationTypeSMS      NotificationType = "sms"      // 短信通知
	NotificationTypeWechat   NotificationType = "wechat"   // 微信通知
	NotificationTypeSystem   NotificationType = "system"   // 系统通知
	NotificationTypePhone    NotificationType = "phone"    // 电话通知
	NotificationTypeMail     NotificationType = "mail"     // 邮寄通知
	NotificationTypeWebhook  NotificationType = "webhook"  // Webhook通知
	NotificationTypeDingTalk NotificationType = "dingtalk" // 钉钉通知
	NotificationTypeTelegram NotificationType = "telegram" // Telegram通知
	NotificationTypePush     NotificationType = "push"     // 推送通知
)

// NotificationStatus 通知状态
type NotificationStatus string

const (
	NotificationStatusPending NotificationStatus = "pending" // 待发送
	NotificationStatusSent    NotificationStatus = "sent"    // 已发送
	NotificationStatusFailed  NotificationStatus = "failed"  // 发送失败
	NotificationStatusRead    NotificationStatus = "read"    // 已读
	NotificationStatusExpired NotificationStatus = "expired" // 已过期
)

// NotificationPriority 通知优先级
type NotificationPriority string

const (
	NotificationPriorityLow      NotificationPriority = "low"      // 低优先级
	NotificationPriorityNormal   NotificationPriority = "normal"   // 普通优先级
	NotificationPriorityHigh     NotificationPriority = "high"     // 高优先级
	NotificationPriorityUrgent   NotificationPriority = "urgent"   // 紧急
	NotificationPriorityCritical NotificationPriority = "critical" // 危急
)

// ReminderTrigger 提醒触发条件
type ReminderTrigger string

const (
	ReminderTriggerManual    ReminderTrigger = "manual"    // 手动触发
	ReminderTriggerScheduled ReminderTrigger = "scheduled" // 定时触发
	ReminderTriggerCondition ReminderTrigger = "condition" // 条件触发
	ReminderTriggerImmediate ReminderTrigger = "immediate" // 立即触发
)

// PatentFeeRecord 专利费用记录表
type PatentFeeRecord struct {
	ID               uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	SHENQINGBH       string     `gorm:"column:shenqingbh;size:50;index;comment:申请号" json:"shenqingbh"`
	PatentType       string     `gorm:"column:patent_type;size:20;comment:专利类型" json:"patent_type"`
	FeeType          string     `gorm:"column:fee_type;size:50;comment:费用类型" json:"fee_type"`
	FeeYear          int        `gorm:"column:fee_year;comment:缴费年度" json:"fee_year"`
	FeeAmount        float64    `gorm:"column:fee_amount;type:decimal(10,2);comment:费用金额" json:"fee_amount"`
	LateFee          float64    `gorm:"column:late_fee;type:decimal(10,2);default:0;comment:滞纳金" json:"late_fee"`
	TotalAmount      float64    `gorm:"column:total_amount;type:decimal(10,2);comment:总金额" json:"total_amount"`
	DueDate          time.Time  `gorm:"column:due_date;comment:缴费截止日期" json:"due_date"`
	GracePeriodEnd   time.Time  `gorm:"column:grace_period_end;comment:宽展期结束日期" json:"grace_period_end"`
	RestorePeriodEnd time.Time  `gorm:"column:restore_period_end;comment:恢复期结束日期" json:"restore_period_end"`
	FeeStatus        string     `gorm:"column:fee_status;size:20;default:'pending';comment:缴费状态" json:"fee_status"`
	PaymentDate      *time.Time `gorm:"column:payment_date;comment:实际缴费日期" json:"payment_date"`
	Notes            string     `gorm:"column:notes;type:text;comment:备注信息" json:"notes"`
	RemainingDays    int        `gorm:"column:remaining_days;comment:剩余天数" json:"remaining_days"`
	CreatedAt        time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (PatentFeeRecord) TableName() string {
	return "patent_fee_records"
}

// FeeCalculationRule 费用计算规则
type FeeCalculationRule struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	RuleName    string    `gorm:"column:rule_name;size:255;comment:规则名称" json:"rule_name"`
	PatentType  string    `gorm:"column:patent_type;size:50;comment:专利类型" json:"patent_type"`
	FeeType     string    `gorm:"column:fee_type;size:50;comment:费用类型" json:"fee_type"`
	StartYear   int       `gorm:"column:start_year;comment:起始年度" json:"start_year"`
	EndYear     int       `gorm:"column:end_year;comment:结束年度" json:"end_year"`
	FeeAmount   float64   `gorm:"column:fee_amount;type:decimal(10,2);comment:费用金额" json:"fee_amount"`
	Description string    `gorm:"column:description;type:text;comment:规则描述" json:"description"`
	IsActive    bool      `gorm:"column:is_active;default:true;comment:是否有效" json:"is_active"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (FeeCalculationRule) TableName() string {
	return "fee_calculation_rules"
}

// PatentFeeSchedule 专利费用缴费计划
type PatentFeeSchedule struct {
	ID                 uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	SHENQINGBH         string     `gorm:"column:shenqingbh;index;size:100;comment:申请号" json:"shenqingbh"`
	PatentType         PatentType `gorm:"column:patent_type;size:50;comment:专利类型" json:"patent_type"`
	ApplicationDate    time.Time  `gorm:"column:application_date;comment:申请日期" json:"application_date"`
	GrantDate          *time.Time `gorm:"column:grant_date;comment:授权日期" json:"grant_date"`
	FirstAnnualFeeYear int        `gorm:"column:first_annual_fee_year;comment:首次年费年度" json:"first_annual_fee_year"`
	LastFeeYear        int        `gorm:"column:last_fee_year;comment:最后缴费年度" json:"last_fee_year"`
	FirstFeeDueDate    time.Time  `gorm:"column:first_fee_due_date;comment:首年度缴费截止日期" json:"first_fee_due_date"`
	LastFeeDueDate     time.Time  `gorm:"column:last_fee_due_date;comment:最后年度缴费截止日期" json:"last_fee_due_date"`
	NextFeeDueDate     time.Time  `gorm:"column:next_fee_due_date;comment:下次缴费截止日期" json:"next_fee_due_date"`
	NextFeeYear        int        `gorm:"column:next_fee_year;comment:下次缴费年度" json:"next_fee_year"`
	NextFeeAmount      float64    `gorm:"column:next_fee_amount;type:decimal(10,2);comment:下次缴费金额" json:"next_fee_amount"`
	TotalFeeAmount     float64    `gorm:"column:total_fee_amount;type:decimal(10,2);comment:总费用金额" json:"total_fee_amount"`
	PaidFeeAmount      float64    `gorm:"column:paid_fee_amount;type:decimal(10,2);default:0;comment:已缴费金额" json:"paid_fee_amount"`
	ExpiryDate         time.Time  `gorm:"column:expiry_date;comment:专利到期日" json:"expiry_date"`
	IsActive           bool       `gorm:"column:is_active;default:true;comment:是否有效" json:"is_active"`
	PaymentStatus      string     `gorm:"column:payment_status;size:20;default:'pending';comment:缴费状态" json:"payment_status"`
	CreatedAt          time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (PatentFeeSchedule) TableName() string {
	return "patent_fee_schedules"
}

// FeeReminder 缴费提醒记录（扩展版）
type FeeReminder struct {
	ID              uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	SHENQINGBH      string     `gorm:"column:shenqingbh;index;size:100;comment:申请号" json:"shenqingbh"`
	FeeRecordID     uint       `gorm:"column:fee_record_id;comment:费用记录ID" json:"fee_record_id"`
	ReminderType    string     `gorm:"column:reminder_type;size:50;comment:提醒类型" json:"reminder_type"`
	ReminderDate    time.Time  `gorm:"column:reminder_date;comment:提醒日期" json:"reminder_date"`
	IsSent          bool       `gorm:"column:is_sent;default:false;comment:是否已发送" json:"is_sent"`
	SentDate        *time.Time `gorm:"column:sent_date;comment:发送日期" json:"sent_date"`
	ReminderContent string     `gorm:"column:reminder_content;type:text;comment:提醒内容" json:"reminder_content"`
	CreatedAt       time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

func (FeeReminder) TableName() string {
	return "fee_reminders"
}

// NotificationTemplate 通知模板
type NotificationTemplate struct {
	ID           uint             `gorm:"primaryKey;autoIncrement" json:"id"`
	TemplateName string           `gorm:"column:template_name;size:100;not null;comment:模板名称" json:"template_name"`
	TemplateCode string           `gorm:"column:template_code;size:50;uniqueIndex;not null;comment:模板代码" json:"template_code"`
	Type         NotificationType `gorm:"column:type;size:20;not null;comment:通知类型" json:"type"`
	Subject      string           `gorm:"column:subject;size:200;comment:通知主题" json:"subject"`
	Content      string           `gorm:"column:content;type:text;not null;comment:通知内容模板" json:"content"`
	Variables    string           `gorm:"column:variables;type:json;comment:模板变量说明" json:"variables"`
	IsActive     bool             `gorm:"column:is_active;default:true;comment:是否启用" json:"is_active"`
	Description  string           `gorm:"column:description;type:text;comment:模板描述" json:"description"`
	CreatedBy    string           `gorm:"column:created_by;size:50;comment:创建人" json:"created_by"`
	CreatedAt    time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}

func (NotificationTemplate) TableName() string {
	return "notification_templates"
}

// NotificationConfig 通知配置
type NotificationConfig struct {
	ID            uint             `gorm:"primaryKey;autoIncrement" json:"id"`
	ConfigName    string           `gorm:"column:config_name;size:100;not null;comment:配置名称" json:"config_name"`
	Type          NotificationType `gorm:"column:type;size:20;not null;comment:通知类型" json:"type"`
	Provider      string           `gorm:"column:provider;size:50;comment:服务提供商" json:"provider"`
	Settings      string           `gorm:"column:settings;type:json;comment:配置参数" json:"settings"`
	IsDefault     bool             `gorm:"column:is_default;default:false;comment:是否默认配置" json:"is_default"`
	IsActive      bool             `gorm:"column:is_active;default:true;comment:是否启用" json:"is_active"`
	MaxRetries    int              `gorm:"column:max_retries;default:3;comment:最大重试次数" json:"max_retries"`
	RetryInterval int              `gorm:"column:retry_interval;default:5;comment:重试间隔(分钟)" json:"retry_interval"`
	RateLimit     int              `gorm:"column:rate_limit;default:100;comment:速率限制(每小时)" json:"rate_limit"`
	CreatedAt     time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}

func (NotificationConfig) TableName() string {
	return "notification_configs"
}

// NotificationRule 通知规则
type NotificationRule struct {
	ID                uint                 `gorm:"primaryKey;autoIncrement" json:"id"`
	RuleName          string               `gorm:"column:rule_name;size:100;not null;comment:规则名称" json:"rule_name"`
	RuleCode          string               `gorm:"column:rule_code;size:50;uniqueIndex;not null;comment:规则代码" json:"rule_code"`
	TriggerType       ReminderTrigger      `gorm:"column:trigger_type;size:20;not null;comment:触发类型" json:"trigger_type"`
	TriggerCondition  string               `gorm:"column:trigger_condition;type:json;comment:触发条件" json:"trigger_condition"`
	NotificationTypes string               `gorm:"column:notification_types;size:200;comment:通知类型列表" json:"notification_types"`
	TemplateID        uint                 `gorm:"column:template_id;comment:通知模板ID" json:"template_id"`
	Priority          NotificationPriority `gorm:"column:priority;size:20;default:'normal';comment:优先级" json:"priority"`
	AdvanceDays       int                  `gorm:"column:advance_days;default:7;comment:提前天数" json:"advance_days"`
	IsActive          bool                 `gorm:"column:is_active;default:true;comment:是否启用" json:"is_active"`
	Description       string               `gorm:"column:description;type:text;comment:规则描述" json:"description"`
	CreatedBy         string               `gorm:"column:created_by;size:50;comment:创建人" json:"created_by"`
	CreatedAt         time.Time            `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time            `gorm:"autoUpdateTime" json:"updated_at"`
}

func (NotificationRule) TableName() string {
	return "notification_rules"
}

// NotificationRecord 通知记录
type NotificationRecord struct {
	ID            uint                 `gorm:"primaryKey;autoIncrement" json:"id"`
	BatchID       string               `gorm:"column:batch_id;size:50;index;comment:批次ID" json:"batch_id"`
	SHENQINGBH    string               `gorm:"column:shenqingbh;index;size:100;comment:申请号" json:"shenqingbh"`
	FeeRecordID   uint                 `gorm:"column:fee_record_id;comment:费用记录ID" json:"fee_record_id"`
	RuleID        uint                 `gorm:"column:rule_id;comment:通知规则ID" json:"rule_id"`
	TemplateID    uint                 `gorm:"column:template_id;comment:通知模板ID" json:"template_id"`
	Type          NotificationType     `gorm:"column:type;size:20;not null;comment:通知类型" json:"type"`
	Priority      NotificationPriority `gorm:"column:priority;size:20;default:'normal';comment:优先级" json:"priority"`
	Recipient     string               `gorm:"column:recipient;size:200;not null;comment:接收人" json:"recipient"`
	Subject       string               `gorm:"column:subject;size:200;comment:通知主题" json:"subject"`
	Content       string               `gorm:"column:content;type:text;not null;comment:通知内容" json:"content"`
	Status        NotificationStatus   `gorm:"column:status;size:20;default:'pending';comment:通知状态" json:"status"`
	ScheduledTime time.Time            `gorm:"column:scheduled_time;comment:计划发送时间" json:"scheduled_time"`
	SentTime      *time.Time           `gorm:"column:sent_time;comment:实际发送时间" json:"sent_time"`
	ReadTime      *time.Time           `gorm:"column:read_time;comment:阅读时间" json:"read_time"`
	RetryCount    int                  `gorm:"column:retry_count;default:0;comment:重试次数" json:"retry_count"`
	ErrorMessage  string               `gorm:"column:error_message;type:text;comment:错误信息" json:"error_message"`
	ExternalID    string               `gorm:"column:external_id;size:100;comment:外部系统ID" json:"external_id"`
	Metadata      string               `gorm:"column:metadata;type:json;comment:元数据" json:"metadata"`
	CreatedAt     time.Time            `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time            `gorm:"autoUpdateTime" json:"updated_at"`
}

func (NotificationRecord) TableName() string {
	return "notification_records"
}

// NotificationSubscription 通知订阅
type NotificationSubscription struct {
	ID               uint             `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID           string           `gorm:"column:user_id;size:50;index;comment:用户ID" json:"user_id"`
	SHENQINGBH       string           `gorm:"column:shenqingbh;index;size:100;comment:申请号" json:"shenqingbh"`
	Type             NotificationType `gorm:"column:type;size:20;not null;comment:通知类型" json:"type"`
	Endpoint         string           `gorm:"column:endpoint;size:200;not null;comment:通知端点" json:"endpoint"`
	IsActive         bool             `gorm:"column:is_active;default:true;comment:是否启用" json:"is_active"`
	AdvanceDays      int              `gorm:"column:advance_days;default:7;comment:提前天数" json:"advance_days"`
	Preferences      string           `gorm:"column:preferences;type:json;comment:偏好设置" json:"preferences"`
	VerificationCode string           `gorm:"column:verification_code;size:100;comment:验证码" json:"verification_code"`
	IsVerified       bool             `gorm:"column:is_verified;default:false;comment:是否已验证" json:"is_verified"`
	VerifiedAt       *time.Time       `gorm:"column:verified_at;comment:验证时间" json:"verified_at"`
	CreatedAt        time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}

func (NotificationSubscription) TableName() string {
	return "notification_subscriptions"
}

// NotificationQueue 通知队列
type NotificationQueue struct {
	ID            uint                 `gorm:"primaryKey;autoIncrement" json:"id"`
	RecordID      uint                 `gorm:"column:record_id;index;comment:通知记录ID" json:"record_id"`
	Type          NotificationType     `gorm:"column:type;size:20;not null;comment:通知类型" json:"type"`
	Priority      NotificationPriority `gorm:"column:priority;size:20;default:'normal';comment:优先级" json:"priority"`
	Status        string               `gorm:"column:status;size:20;default:'queued';comment:队列状态" json:"status"`
	ScheduledTime time.Time            `gorm:"column:scheduled_time;index;comment:计划执行时间" json:"scheduled_time"`
	ProcessedTime *time.Time           `gorm:"column:processed_time;comment:处理时间" json:"processed_time"`
	RetryCount    int                  `gorm:"column:retry_count;default:0;comment:重试次数" json:"retry_count"`
	NextRetryTime *time.Time           `gorm:"column:next_retry_time;comment:下次重试时间" json:"next_retry_time"`
	ErrorMessage  string               `gorm:"column:error_message;type:text;comment:错误信息" json:"error_message"`
	CreatedAt     time.Time            `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time            `gorm:"autoUpdateTime" json:"updated_at"`
}

func (NotificationQueue) TableName() string {
	return "notification_queue"
}

// NotificationStatistics 通知统计
type NotificationStatistics struct {
	ID              uint             `gorm:"primaryKey;autoIncrement" json:"id"`
	Date            time.Time        `gorm:"column:date;index;comment:统计日期" json:"date"`
	Type            NotificationType `gorm:"column:type;size:20;comment:通知类型" json:"type"`
	TotalSent       int              `gorm:"column:total_sent;default:0;comment:发送总数" json:"total_sent"`
	TotalSuccess    int              `gorm:"column:total_success;default:0;comment:成功总数" json:"total_success"`
	TotalFailed     int              `gorm:"column:total_failed;default:0;comment:失败总数" json:"total_failed"`
	TotalRead       int              `gorm:"column:total_read;default:0;comment:阅读总数" json:"total_read"`
	SuccessRate     float64          `gorm:"column:success_rate;type:decimal(5,2);default:0;comment:成功率" json:"success_rate"`
	ReadRate        float64          `gorm:"column:read_rate;type:decimal(5,2);default:0;comment:阅读率" json:"read_rate"`
	AvgDeliveryTime int              `gorm:"column:avg_delivery_time;default:0;comment:平均送达时间(秒)" json:"avg_delivery_time"`
	CreatedAt       time.Time        `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time        `gorm:"autoUpdateTime" json:"updated_at"`
}

func (NotificationStatistics) TableName() string {
	return "notification_statistics"
}

// NoticeReminderType 通知书提醒类型
type NoticeReminderType string

const (
	NoticeReminderTypeForward NoticeReminderType = "forward" // 转发提醒
	NoticeReminderTypeTime    NoticeReminderType = "time"    // 时间提醒（发文日+2个月）
	NoticeReminderTypeInform  NoticeReminderType = "inform"  // 转发告知
)

// NoticeReminderRule 通知书费用提醒规则
type NoticeReminderRule struct {
	ID           uint               `gorm:"primaryKey;autoIncrement" json:"id"`
	NoticeCode   string             `gorm:"column:notice_code;size:10;uniqueIndex;comment:通知书编码" json:"notice_code"`
	NoticeName   string             `gorm:"column:notice_name;size:255;comment:通知书名称" json:"notice_name"`
	ReminderType NoticeReminderType `gorm:"column:reminder_type;size:20;comment:提醒类型" json:"reminder_type"`
	BaseMonths   int                `gorm:"column:base_months;default:0;comment:基础月数" json:"base_months"`
	BaseDays     int                `gorm:"column:base_days;default:0;comment:基础天数" json:"base_days"`
	IsActive     bool               `gorm:"column:is_active;default:true;comment:是否启用" json:"is_active"`
	Priority     int                `gorm:"column:priority;default:0;comment:优先级" json:"priority"`
	Description  string             `gorm:"column:description;type:text;comment:规则描述" json:"description"`
	CreatedAt    time.Time          `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time          `gorm:"autoUpdateTime" json:"updated_at"`
}

func (NoticeReminderRule) TableName() string {
	return "notice_reminder_rules"
}
