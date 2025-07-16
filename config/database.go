package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"patent-api/internal/model"
)

var DB *gorm.DB

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	UseSQLite      bool   `json:"use_sqlite"`
	SQLitePassword string `json:"sqlite_password"`
	SQLiteFile     string `json:"sqlite_file"`
	MySQLHost      string `json:"mysql_host"`
	MySQLPort      string `json:"mysql_port"`
	MySQLUser      string `json:"mysql_user"`
	MySQLPassword  string `json:"mysql_password"`
	MySQLDatabase  string `json:"mysql_database"`
}

// init 初始化时加载.env文件
func init() {
	// 尝试加载.env文件，如果不存在也不报错
	if err := godotenv.Load(); err != nil {
		log.Printf("未找到.env文件，使用默认配置: %v", err)
	}
}

// GetDatabaseConfig 获取数据库配置
func GetDatabaseConfig() *DatabaseConfig {
	// 优先使用环境变量配置
	config := &DatabaseConfig{
		UseSQLite:      getEnvBool("USE_SQLITE", true), // 默认使用SQLite
		SQLitePassword: getEnv("SQLITE_PASSWORD", ""),
		SQLiteFile:     getEnv("SQLITE_FILE", "patent.db"),
		MySQLHost:      getEnv("DB_HOST", "127.0.0.1"),
		MySQLPort:      getEnv("DB_PORT", "3306"),
		MySQLUser:      getEnv("DB_USER", "root"),
		MySQLPassword:  getEnv("DB_PASSWORD", ""),
		MySQLDatabase:  getEnv("DB_NAME", "patents"),
	}

	return config
}

// InitDB 初始化数据库连接
func InitDB() (*gorm.DB, error) {
	config := GetDatabaseConfig()

	var db *gorm.DB
	var err error

	// 设置GORM配置
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		// 禁用外键约束
		DisableForeignKeyConstraintWhenMigrating: true,
	}

	if config.UseSQLite {
		// 使用SQLite数据库
		dsn := config.SQLiteFile
		if config.SQLitePassword != "" {
			dsn += "?_auth&_auth_user=admin&_auth_pass=" + config.SQLitePassword + "&_auth_crypt=SHA256"
		}

		// 确保SQLite文件目录存在
		if dir := filepath.Dir(config.SQLiteFile); dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("创建SQLite目录失败: %v", err)
			}
		}

		db, err = gorm.Open(sqlite.Open(dsn), gormConfig)
		if err != nil {
			return nil, fmt.Errorf("连接SQLite数据库失败: %v", err)
		}
		log.Printf("✅ SQLite数据库连接成功: %s", config.SQLiteFile)
	} else {
		// 使用MySQL数据库
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			config.MySQLUser, config.MySQLPassword, config.MySQLHost, config.MySQLPort, config.MySQLDatabase)

		db, err = gorm.Open(mysql.Open(dsn), gormConfig)
		if err != nil {
			return nil, fmt.Errorf("连接MySQL数据库失败: %v", err)
		}
		log.Printf("✅ MySQL数据库连接成功: %s:%s/%s", config.MySQLHost, config.MySQLPort, config.MySQLDatabase)
	}

	// 获取底层sql.DB对象并配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取数据库连接失败: %v", err)
	}

	// 设置连接池参数
	sqlDB.SetMaxIdleConns(10)           // 设置最大空闲连接数
	sqlDB.SetMaxOpenConns(100)          // 设置最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Hour) // 设置连接最大生存时间

	// 测试数据库连接
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("数据库连接测试失败: %v", err)
	}

	DB = db

	// 自动迁移数据库表
	if err := autoMigrate(db); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %v", err)
	}

	return db, nil
}

// autoMigrate 自动迁移数据库表
func autoMigrate(db *gorm.DB) error {
	log.Println("🔄 开始数据库表迁移...")

	// 迁移所有模型 - 对应数据库的25个表（包含7个通知模块表、5个认证表和2个统一提醒表）
	err := db.AutoMigrate(
		// 核心通知书相关表 (统一版本)
		&model.PatentNotice{},     // patent_notices
		&model.PatentAttachment{}, // patent_attachments
		&model.NoticeDetail{},     // notice_details
		&model.XMLFileInfo{},      // xml_file_infos

		// 费用相关表
		&model.PatentFeeRecord{},   // patent_fee_records
		&model.PatentFeeSchedule{}, // patent_fee_schedules
		&model.FeeReminder{},       // fee_reminders

		// 业务关系表
		&model.PatentCustomer{},  // patent_customers
		&model.PatentAgent{},     // patent_agents
		&model.PatentBusiness{},  // patent_business
		&model.PatentMediaFile{}, // patent_media_files

		// 通知模块相关表 (新增7个表)
		&model.NotificationTemplate{},     // notification_templates
		&model.NotificationConfig{},       // notification_configs
		&model.NotificationRule{},         // notification_rules
		&model.NotificationRecord{},       // notification_records
		&model.NotificationSubscription{}, // notification_subscriptions
		&model.NotificationQueue{},        // notification_queue
		&model.NotificationStatistics{},   // notification_statistics

		// 用户认证相关表 (新增5个表)
		&model.User{},           // users
		&model.UserSession{},    // user_sessions
		&model.UserLoginLog{},   // user_login_logs
		&model.Permission{},     // permissions
		&model.RolePermission{}, // role_permissions

		// 统一提醒系统相关表 (新增2个表)
		&model.UnifiedReminderRule{},   // unified_reminder_rules
		&model.UnifiedReminderRecord{}, // unified_reminder_records

		// 通知书提醒规则表 (独立系统)
		&model.NoticeReminderRule{}, // notice_reminder_rules
	)
	if err != nil {
		return err
	}

	log.Println("✅ 数据库表迁移完成 - 共迁移26个表（包含7个通知模块表、5个认证表、2个统一提醒表和1个通知书提醒表）")

	// 初始化统一提醒系统默认规则
	if err := InitializeUnifiedReminderRules(db); err != nil {
		log.Printf("⚠️ 初始化统一提醒规则失败: %v", err)
	} else {
		log.Println("✅ 统一提醒系统默认规则已初始化")
	}

	// 初始化通知模块默认数据
	if err := InitializeNotificationModule(db); err != nil {
		log.Printf("⚠️ 初始化通知模块失败: %v", err)
	} else {
		log.Println("✅ 通知模块默认数据已初始化")
	}

	// 初始化通知书提醒规则
	if err := InitializeNoticeReminderRules(db); err != nil {
		log.Printf("⚠️ 初始化通知书提醒规则失败: %v", err)
	} else {
		log.Println("✅ 通知书提醒规则已初始化")
	}

	// 更新费用计划表字段
	if err := UpdateFeeScheduleTable(db); err != nil {
		log.Printf("⚠️ 更新费用计划表失败: %v", err)
	} else {
		log.Println("✅ 费用计划表字段已更新")
	}

	return nil
}

// InitializeUnifiedReminderRules 初始化统一提醒系统默认规则
func InitializeUnifiedReminderRules(db *gorm.DB) error {
	// 检查是否已有规则数据
	var count int64
	if err := db.Model(&model.UnifiedReminderRule{}).Count(&count).Error; err != nil {
		return fmt.Errorf("检查规则数据失败: %v", err)
	}

	// 如果已有规则数据，跳过初始化
	if count > 0 {
		log.Printf("📋 统一提醒规则已存在 %d 条记录，跳过初始化", count)
		return nil
	}

	// 默认规则数据
	defaultRules := []model.UnifiedReminderRule{
		// 缴费提醒规则（仅适用于专利缴费相关）
		{
			RuleName:          "年费缴费提醒",
			RuleCode:          "fee_annual_reminder",
			ReminderType:      model.ReminderTypeFee,
			Category:          model.ReminderCategoryAnnualFee,
			TriggerCondition:  `{"keywords": ["年费", "维持费"], "notice_types": []}`,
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
			TriggerCondition:  `{"keywords": ["维持费"], "notice_types": []}`,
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
			TriggerCondition:  `{"keywords": ["滞纳金"], "notice_types": []}`,
			AdvanceDays:       0,
			Priority:          model.ReminderPriorityCritical,
			NotificationTypes: "email,sms,wechat,system",
			IsActive:          true,
			Description:       "专利缴费滞纳金提醒，立即通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "恢复费提醒",
			RuleCode:          "fee_restoration_reminder",
			ReminderType:      model.ReminderTypeFee,
			Category:          model.ReminderCategoryRestorationFee,
			TriggerCondition:  `{"keywords": ["恢复费"], "notice_types": []}`,
			AdvanceDays:       7,
			Priority:          model.ReminderPriorityUrgent,
			NotificationTypes: "email,sms,wechat,system",
			IsActive:          true,
			Description:       "专利恢复费提醒，提前7天通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "申请费提醒",
			RuleCode:          "fee_application_reminder",
			ReminderType:      model.ReminderTypeFee,
			Category:          model.ReminderCategoryApplicationFee,
			TriggerCondition:  `{"keywords": ["申请费"], "notice_types": []}`,
			AdvanceDays:       15,
			Priority:          model.ReminderPriorityNormal,
			NotificationTypes: "email,system",
			IsActive:          true,
			Description:       "专利申请费提醒，提前15天通知",
			CreatedBy:         "system",
		},

		// 通知书提醒规则（基于通知书代码和类型）
		{
			RuleName:          "复审请求受理通知书答复提醒",
			RuleCode:          "notice_200905_response",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryResponse,
			TriggerCondition:  `{"notice_codes": ["200905"], "keywords": ["复审请求受理通知书"]}`,
			AdvanceDays:       7,
			Priority:          model.ReminderPriorityUrgent,
			NotificationTypes: "email,sms,wechat,system",
			IsActive:          true,
			Description:       "复审请求受理通知书将在发文日+2个月到期，请及时处理",
			CreatedBy:         "system",
		},
		{
			RuleName:          "视为放弃取得专利权通知书转发告知",
			RuleCode:          "notice_200601_forward",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryForward,
			TriggerCondition:  `{"notice_codes": ["200601"], "keywords": ["视为放弃取得专利权通知书"]}`,
			AdvanceDays:       0,
			Priority:          model.ReminderPriorityNormal,
			NotificationTypes: "email,system",
			IsActive:          true,
			Description:       "视为放弃取得专利权通知书，请选择转发渠道进行转发",
			CreatedBy:         "system",
		},
		{
			RuleName:          "退款审批通知书转发提醒",
			RuleCode:          "notice_200027_forward_urgent",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryForward,
			TriggerCondition:  `{"notice_codes": ["200027"], "keywords": ["退款审批通知书"]}`,
			AdvanceDays:       0,
			Priority:          model.ReminderPriorityUrgent,
			NotificationTypes: "email,sms,wechat,system",
			IsActive:          true,
			Description:       "退款审批通知书，立即提醒并转发",
			CreatedBy:         "system",
		},
		{
			RuleName:          "审查意见通知书答复提醒",
			RuleCode:          "notice_examination_response",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryResponse,
			TriggerCondition:  `{"keywords": ["审查意见通知书", "第一次审查意见", "第二次审查意见", "第三次审查意见"]}`,
			AdvanceDays:       7,
			Priority:          model.ReminderPriorityUrgent,
			NotificationTypes: "email,sms,wechat,system",
			IsActive:          true,
			Description:       "审查意见通知书答复期限提醒，提前7天通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "补正通知书答复提醒",
			RuleCode:          "notice_correction_response",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryResponse,
			TriggerCondition:  `{"keywords": ["补正通知书", "补正"]}`,
			AdvanceDays:       7,
			Priority:          model.ReminderPriorityUrgent,
			NotificationTypes: "email,sms,wechat,system",
			IsActive:          true,
			Description:       "补正通知书答复期限提醒，提前7天通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "驳回通知书答复提醒",
			RuleCode:          "notice_rejection_response",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryResponse,
			TriggerCondition:  `{"keywords": ["驳回决定", "驳回通知书"]}`,
			AdvanceDays:       7,
			Priority:          model.ReminderPriorityUrgent,
			NotificationTypes: "email,sms,wechat,system",
			IsActive:          true,
			Description:       "驳回通知书答复期限提醒，提前7天通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "办理登记手续通知书提醒",
			RuleCode:          "notice_registration_reminder",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryResponse,
			TriggerCondition:  `{"keywords": ["办理登记手续通知书"]}`,
			AdvanceDays:       7,
			Priority:          model.ReminderPriorityHigh,
			NotificationTypes: "email,sms,system",
			IsActive:          true,
			Description:       "办理登记手续通知书提醒，提前7天通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "缴费通知书提醒",
			RuleCode:          "notice_payment_reminder",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryResponse,
			TriggerCondition:  `{"keywords": ["缴费通知书"]}`,
			AdvanceDays:       7,
			Priority:          model.ReminderPriorityHigh,
			NotificationTypes: "email,sms,system",
			IsActive:          true,
			Description:       "缴费通知书提醒，提前7天通知",
			CreatedBy:         "system",
		},
		{
			RuleName:          "其他通知书告知提醒",
			RuleCode:          "notice_other_inform",
			ReminderType:      model.ReminderTypeNotice,
			Category:          model.ReminderCategoryInform,
			TriggerCondition:  `{"keywords": []}`,
			AdvanceDays:       0,
			Priority:          model.ReminderPriorityNormal,
			NotificationTypes: "email,system",
			IsActive:          true,
			Description:       "其他通知书告知提醒，立即通知",
			CreatedBy:         "system",
		},
	}

	// 批量插入默认规则
	if err := db.Create(&defaultRules).Error; err != nil {
		return fmt.Errorf("插入默认规则失败: %v", err)
	}

	log.Printf("📋 成功插入 %d 条统一提醒默认规则", len(defaultRules))
	return nil
}

// GetDB 获取数据库连接实例
func GetDB() *gorm.DB {
	if DB == nil {
		log.Fatal("数据库连接未初始化，请先调用 InitDB()")
	}
	return DB
}

// CloseDB 关闭数据库连接
func CloseDB() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool 获取布尔类型环境变量
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1"
	}
	return defaultValue
}

// IsDBConnected 检查数据库连接状态
func IsDBConnected() bool {
	if DB == nil {
		return false
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return false
	}

	return sqlDB.Ping() == nil
}

// GetDBStats 获取数据库连接统计信息
func GetDBStats() map[string]interface{} {
	if DB == nil {
		return map[string]interface{}{
			"connected": false,
			"error":     "数据库未初始化",
		}
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return map[string]interface{}{
			"connected": false,
			"error":     err.Error(),
		}
	}

	stats := sqlDB.Stats()
	return map[string]interface{}{
		"connected":            true,
		"max_open_connections": stats.MaxOpenConnections,
		"open_connections":     stats.OpenConnections,
		"in_use":               stats.InUse,
		"idle":                 stats.Idle,
	}
}

// InitializeNotificationModule 初始化通知模块默认数据
func InitializeNotificationModule(db *gorm.DB) error {
	// 检查是否已有通知模板数据
	var count int64
	if err := db.Model(&model.NotificationTemplate{}).Count(&count).Error; err != nil {
		return fmt.Errorf("检查通知模板数据失败: %v", err)
	}

	// 如果已有数据，跳过初始化
	if count > 0 {
		log.Printf("📋 通知模板已存在 %d 条记录，跳过初始化", count)
		return nil
	}

	// 默认通知模板
	defaultTemplates := []model.NotificationTemplate{
		{
			TemplateName: "邮件缴费提醒模板",
			TemplateCode: "fee_reminder_email",
			Type:         "email",
			Subject:      "专利缴费提醒 - {{patent_title}}",
			Content: `尊敬的{{recipient_name}}：

您的专利"{{patent_title}}"（申请号：{{shenqingbh}}）即将到期，请及时缴费。

缴费信息：
- 费用类型：{{fee_type}}
- 费用金额：{{fee_amount}}元
- 缴费截止日期：{{due_date}}
- 剩余天数：{{remaining_days}}天

请登录系统查看详细信息并完成缴费。

此邮件为系统自动发送，请勿回复。`,
			Variables:   `{"recipient_name":"收件人姓名","patent_title":"专利标题","shenqingbh":"申请号","fee_type":"费用类型","fee_amount":"费用金额","due_date":"截止日期","remaining_days":"剩余天数"}`,
			IsActive:    true,
			Description: "专利缴费邮件提醒模板",
			CreatedBy:   "system",
		},
		{
			TemplateName: "短信缴费提醒模板",
			TemplateCode: "fee_reminder_sms",
			Type:         "sms",
			Subject:      "",
			Content:      "【专利管理】您的专利{{shenqingbh}}即将到期，{{fee_type}}{{fee_amount}}元，截止{{due_date}}，剩余{{remaining_days}}天，请及时缴费。",
			Variables:    `{"shenqingbh":"申请号","fee_type":"费用类型","fee_amount":"费用金额","due_date":"截止日期","remaining_days":"剩余天数"}`,
			IsActive:     true,
			Description:  "专利缴费短信提醒模板",
			CreatedBy:    "system",
		},
		{
			TemplateName: "系统通知模板",
			TemplateCode: "fee_reminder_system",
			Type:         "system",
			Subject:      "缴费提醒",
			Content:      "您的专利\"{{patent_title}}\"（申请号：{{shenqingbh}}）有{{fee_type}}需要缴纳，金额{{fee_amount}}元，截止日期{{due_date}}，剩余{{remaining_days}}天。",
			Variables:    `{"patent_title":"专利标题","shenqingbh":"申请号","fee_type":"费用类型","fee_amount":"费用金额","due_date":"截止日期","remaining_days":"剩余天数"}`,
			IsActive:     true,
			Description:  "专利缴费系统通知模板",
			CreatedBy:    "system",
		},
		{
			TemplateName: "微信缴费提醒模板",
			TemplateCode: "fee_reminder_wechat",
			Type:         "wechat",
			Subject:      "专利缴费提醒",
			Content:      "您的专利\"{{patent_title}}\"（申请号：{{shenqingbh}}）即将到期，{{fee_type}}{{fee_amount}}元，截止{{due_date}}，剩余{{remaining_days}}天，请及时缴费。",
			Variables:    `{"patent_title":"专利标题","shenqingbh":"申请号","fee_type":"费用类型","fee_amount":"费用金额","due_date":"截止日期","remaining_days":"剩余天数"}`,
			IsActive:     true,
			Description:  "专利缴费微信提醒模板",
			CreatedBy:    "system",
		},
	}

	// 默认通知配置
	defaultConfigs := []model.NotificationConfig{
		{
			ConfigName:    "邮件服务配置",
			Type:          "email",
			Provider:      "smtp",
			Settings:      `{"host":"smtp.example.com","port":587,"username":"noreply@example.com","password":"password","encryption":"tls"}`,
			IsDefault:     true,
			IsActive:      true,
			MaxRetries:    3,
			RetryInterval: 5,
			RateLimit:     100,
		},
		{
			ConfigName:    "短信服务配置",
			Type:          "sms",
			Provider:      "aliyun",
			Settings:      `{"access_key_id":"your_access_key","access_key_secret":"your_secret","sign_name":"专利管理","template_code":"SMS_123456789"}`,
			IsDefault:     true,
			IsActive:      true,
			MaxRetries:    3,
			RetryInterval: 5,
			RateLimit:     100,
		},
		{
			ConfigName:    "微信服务配置",
			Type:          "wechat",
			Provider:      "wechat_official",
			Settings:      `{"app_id":"your_app_id","app_secret":"your_app_secret","template_id":"template_id_123"}`,
			IsDefault:     true,
			IsActive:      true,
			MaxRetries:    3,
			RetryInterval: 5,
			RateLimit:     100,
		},
	}

	// 批量插入默认模板
	if err := db.Create(&defaultTemplates).Error; err != nil {
		return fmt.Errorf("插入默认通知模板失败: %v", err)
	}

	// 批量插入默认配置
	if err := db.Create(&defaultConfigs).Error; err != nil {
		return fmt.Errorf("插入默认通知配置失败: %v", err)
	}

	log.Printf("📋 成功插入 %d 条通知模板和 %d 条通知配置", len(defaultTemplates), len(defaultConfigs))
	return nil
}

// InitializeNoticeReminderRules 初始化通知书提醒规则
func InitializeNoticeReminderRules(db *gorm.DB) error {
	// 检查是否已有通知书提醒规则数据
	var count int64
	if err := db.Model(&model.NoticeReminderRule{}).Count(&count).Error; err != nil {
		return fmt.Errorf("检查通知书提醒规则数据失败: %v", err)
	}

	// 如果已有数据，跳过初始化
	if count > 0 {
		log.Printf("📋 通知书提醒规则已存在 %d 条记录，跳过初始化", count)
		return nil
	}

	// 默认通知书提醒规则
	defaultRules := []model.NoticeReminderRule{
		{NoticeCode: "200101", NoticeName: "专利申请受理通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 专利申请受理通知书"},
		{NoticeCode: "200021", NoticeName: "费用减缴审批通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 费用减缴审批通知书"},
		{NoticeCode: "200602", NoticeName: "办理登记手续通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 办理登记手续通知书"},
		{NoticeCode: "200028", NoticeName: "手续合格通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 手续合格通知书"},
		{NoticeCode: "200701", NoticeName: "缴费通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 缴费通知书"},
		{NoticeCode: "210401", NoticeName: "第一次审查意见通知书 发明", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 3, Description: "通知书提醒规则 - 第一次审查意见通知书 发明"},
		{NoticeCode: "400002", NoticeName: "实用新型专利证书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 实用新型专利证书"},
		{NoticeCode: "210304", NoticeName: "发明专利申请初步审查合格通知书", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 发明专利申请初步审查合格通知书"},
		{NoticeCode: "220302", NoticeName: "第N次补正通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 第N次补正通知书"},
		{NoticeCode: "220301", NoticeName: "第N次审查意见通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 第N次审查意见通知书"},
		{NoticeCode: "210308", NoticeName: "发明专利申请公布及进入实质审查通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 发明专利申请公布及进入实质审查通知书"},
		{NoticeCode: "210403", NoticeName: "第N次审查意见通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 第N次审查意见通知书"},
		{NoticeCode: "200103", NoticeName: "缴纳申请费通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 缴纳申请费通知书"},
		{NoticeCode: "210305", NoticeName: "发明专利申请公布通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 发明专利申请公布通知书"},
		{NoticeCode: "200020", NoticeName: "审查业务专用函", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 审查业务专用函"},
		{NoticeCode: "200023", NoticeName: "视为未提出通知书", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 视为未提出通知书"},
		{NoticeCode: "200022", NoticeName: "视为撤回通知书", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 视为撤回通知书"},
		{NoticeCode: "200702", NoticeName: "专利权终止通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 专利权终止通知书"},
		{NoticeCode: "210407", NoticeName: "驳回决定", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 驳回决定"},
		{NoticeCode: "200305", NoticeName: "驳回决定", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 驳回决定"},
		{NoticeCode: "230301", NoticeName: "第N次补正通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 第N次补正通知书"},
		{NoticeCode: "400003", NoticeName: "外观设计专利证书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 外观设计专利证书"},
		{NoticeCode: "200601", NoticeName: "视为放弃取得专利权通知书", ReminderType: model.NoticeReminderTypeInform, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 视为放弃取得专利权通知书"},
		{NoticeCode: "200026", NoticeName: "恢复权利请求审批通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 恢复权利请求审批通知书"},
		{NoticeCode: "230302", NoticeName: "第N次审查意见通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 第N次审查意见通知书"},
		{NoticeCode: "210307", NoticeName: "发明专利申请进入实质审查阶段通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 发明专利申请进入实质审查阶段通知书"},
		{NoticeCode: "200029", NoticeName: "办理手续补正通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 办理手续补正通知书"},
		{NoticeCode: "400001", NoticeName: "发明专利证书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 发明专利证书"},
		{NoticeCode: "200027", NoticeName: "退款审批通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 退款审批通知书"},
		{NoticeCode: "200301", NoticeName: "重新确定申请日通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 重新确定申请日通知书"},
		{NoticeCode: "200032", NoticeName: "办理恢复权利手续补正通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 办理恢复权利手续补正通知书"},
		{NoticeCode: "200905", NoticeName: "复审请求受理通知书", ReminderType: model.NoticeReminderTypeTime, BaseMonths: 2, BaseDays: 0, IsActive: true, Priority: 2, Description: "通知书提醒规则 - 复审请求受理通知书"},
		{NoticeCode: "200025", NoticeName: "修改更正通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 修改更正通知书"},
		{NoticeCode: "200912", NoticeName: "复审决定书（首页）", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 复审决定书（首页）"},
		{NoticeCode: "200024", NoticeName: "延长期限审批通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 延长期限审批通知书"},
		{NoticeCode: "200031", NoticeName: "补缴费用通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 补缴费用通知书"},
		{NoticeCode: "210306", NoticeName: "实审请求期限届满前通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 实审请求期限届满前通知书"},
		{NoticeCode: "200047", NoticeName: "专利申请停止优先审查通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 专利申请停止优先审查通知书"},
		{NoticeCode: "200102", NoticeName: "文件不受理通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 文件不受理通知书"},
		{NoticeCode: "200913", NoticeName: "复审案件结案通知书", ReminderType: model.NoticeReminderTypeForward, BaseMonths: 0, BaseDays: 0, IsActive: true, Priority: 1, Description: "通知书提醒规则 - 复审案件结案通知书"},
	}

	// 批量插入默认规则
	if err := db.Create(&defaultRules).Error; err != nil {
		return fmt.Errorf("插入默认通知书提醒规则失败: %v", err)
	}

	log.Printf("📋 成功插入 %d 条通知书提醒规则", len(defaultRules))
	return nil
}

// UpdateFeeScheduleTable 更新费用计划表字段
func UpdateFeeScheduleTable(db *gorm.DB) error {
	// 检查表是否存在
	if !db.Migrator().HasTable(&model.PatentFeeSchedule{}) {
		log.Println("⚠️ 费用计划表不存在，跳过字段更新")
		return nil
	}

	// 检查字段是否已存在
	hasFirstFeeDueDate := db.Migrator().HasColumn(&model.PatentFeeSchedule{}, "first_fee_due_date")
	hasLastFeeDueDate := db.Migrator().HasColumn(&model.PatentFeeSchedule{}, "last_fee_due_date")
	hasNextFeeDueDate := db.Migrator().HasColumn(&model.PatentFeeSchedule{}, "next_fee_due_date")
	hasNextFeeYear := db.Migrator().HasColumn(&model.PatentFeeSchedule{}, "next_fee_year")
	hasNextFeeAmount := db.Migrator().HasColumn(&model.PatentFeeSchedule{}, "next_fee_amount")
	hasTotalFeeAmount := db.Migrator().HasColumn(&model.PatentFeeSchedule{}, "total_fee_amount")
	hasPaidFeeAmount := db.Migrator().HasColumn(&model.PatentFeeSchedule{}, "paid_fee_amount")
	hasPaymentStatus := db.Migrator().HasColumn(&model.PatentFeeSchedule{}, "payment_status")

	// 如果所有字段都已存在，跳过更新
	if hasFirstFeeDueDate && hasLastFeeDueDate && hasNextFeeDueDate && hasNextFeeYear &&
		hasNextFeeAmount && hasTotalFeeAmount && hasPaidFeeAmount && hasPaymentStatus {
		log.Println("📋 费用计划表字段已存在，跳过更新")
		return nil
	}

	// 添加缺失的字段
	if !hasFirstFeeDueDate {
		if err := db.Exec("ALTER TABLE patent_fee_schedules ADD COLUMN first_fee_due_date DATETIME").Error; err != nil {
			log.Printf("⚠️ 添加 first_fee_due_date 字段失败: %v", err)
		}
	}
	if !hasLastFeeDueDate {
		if err := db.Exec("ALTER TABLE patent_fee_schedules ADD COLUMN last_fee_due_date DATETIME").Error; err != nil {
			log.Printf("⚠️ 添加 last_fee_due_date 字段失败: %v", err)
		}
	}
	if !hasNextFeeDueDate {
		if err := db.Exec("ALTER TABLE patent_fee_schedules ADD COLUMN next_fee_due_date DATETIME").Error; err != nil {
			log.Printf("⚠️ 添加 next_fee_due_date 字段失败: %v", err)
		}
	}
	if !hasNextFeeYear {
		if err := db.Exec("ALTER TABLE patent_fee_schedules ADD COLUMN next_fee_year INTEGER").Error; err != nil {
			log.Printf("⚠️ 添加 next_fee_year 字段失败: %v", err)
		}
	}
	if !hasNextFeeAmount {
		if err := db.Exec("ALTER TABLE patent_fee_schedules ADD COLUMN next_fee_amount DECIMAL(10,2)").Error; err != nil {
			log.Printf("⚠️ 添加 next_fee_amount 字段失败: %v", err)
		}
	}
	if !hasTotalFeeAmount {
		if err := db.Exec("ALTER TABLE patent_fee_schedules ADD COLUMN total_fee_amount DECIMAL(10,2)").Error; err != nil {
			log.Printf("⚠️ 添加 total_fee_amount 字段失败: %v", err)
		}
	}
	if !hasPaidFeeAmount {
		if err := db.Exec("ALTER TABLE patent_fee_schedules ADD COLUMN paid_fee_amount DECIMAL(10,2) DEFAULT 0").Error; err != nil {
			log.Printf("⚠️ 添加 paid_fee_amount 字段失败: %v", err)
		}
	}
	if !hasPaymentStatus {
		if err := db.Exec("ALTER TABLE patent_fee_schedules ADD COLUMN payment_status VARCHAR(20) DEFAULT 'pending'").Error; err != nil {
			log.Printf("⚠️ 添加 payment_status 字段失败: %v", err)
		}
	}

	// 创建索引
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_patent_fee_schedules_next_fee_due_date ON patent_fee_schedules(next_fee_due_date)",
		"CREATE INDEX IF NOT EXISTS idx_patent_fee_schedules_payment_status ON patent_fee_schedules(payment_status)",
		"CREATE INDEX IF NOT EXISTS idx_patent_fee_schedules_first_fee_due_date ON patent_fee_schedules(first_fee_due_date)",
		"CREATE INDEX IF NOT EXISTS idx_patent_fee_schedules_last_fee_due_date ON patent_fee_schedules(last_fee_due_date)",
	}

	for _, index := range indexes {
		if err := db.Exec(index).Error; err != nil {
			log.Printf("⚠️ 创建索引失败: %v", err)
		}
	}

	log.Println("📋 费用计划表字段更新完成")
	return nil
}
