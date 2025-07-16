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
	)
	if err != nil {
		return err
	}

	log.Println("✅ 数据库表迁移完成 - 共迁移25个表（包含7个通知模块表、5个认证表和2个统一提醒表）")

	// 初始化统一提醒系统默认规则
	if err := InitializeUnifiedReminderRules(db); err != nil {
		log.Printf("⚠️ 初始化统一提醒规则失败: %v", err)
	} else {
		log.Println("✅ 统一提醒系统默认规则已初始化")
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
