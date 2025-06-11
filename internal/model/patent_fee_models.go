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
	PatentType  PatentType
	StartYear   int     // 起始年度
	EndYear     int     // 结束年度
	FeeAmount   float64 // 费用金额
	Description string  // 规则描述
}

// PatentFeeSchedule 专利费用缴费计划
type PatentFeeSchedule struct {
	ID                 uint       `gorm:"primaryKey;autoIncrement"`
	SHENQINGBH         string     `gorm:"column:shenqingbh;index;size:100;comment:申请号"`
	PatentType         PatentType `gorm:"column:patent_type;size:50;comment:专利类型"`
	ApplicationDate    time.Time  `gorm:"column:application_date;comment:申请日期"`
	GrantDate          *time.Time `gorm:"column:grant_date;comment:授权日期"`
	FirstAnnualFeeYear int        `gorm:"column:first_annual_fee_year;comment:首次年费年度"`
	LastFeeYear        int        `gorm:"column:last_fee_year;comment:最后缴费年度"`
	ExpiryDate         time.Time  `gorm:"column:expiry_date;comment:专利到期日"`
	IsActive           bool       `gorm:"column:is_active;default:true;comment:是否有效"`
	CreatedAt          time.Time  `gorm:"autoCreateTime"`
	UpdatedAt          time.Time  `gorm:"autoUpdateTime"`
}

func (PatentFeeSchedule) TableName() string {
	return "patent_fee_schedules"
}

// FeeReminder 缴费提醒记录
type FeeReminder struct {
	ID              uint       `gorm:"primaryKey;autoIncrement"`
	SHENQINGBH      string     `gorm:"column:shenqingbh;index;size:100;comment:申请号"`
	FeeRecordID     uint       `gorm:"column:fee_record_id;comment:费用记录ID"`
	ReminderType    string     `gorm:"column:reminder_type;size:50;comment:提醒类型"`
	ReminderDate    time.Time  `gorm:"column:reminder_date;comment:提醒日期"`
	IsSent          bool       `gorm:"column:is_sent;default:false;comment:是否已发送"`
	SentDate        *time.Time `gorm:"column:sent_date;comment:发送日期"`
	ReminderContent string     `gorm:"column:reminder_content;type:text;comment:提醒内容"`
	CreatedAt       time.Time  `gorm:"autoCreateTime"`
	UpdatedAt       time.Time  `gorm:"autoUpdateTime"`
}

func (FeeReminder) TableName() string {
	return "fee_reminders"
}
