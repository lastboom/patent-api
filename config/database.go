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

	// 迁移所有模型 - 对应数据库的23个表（增加5个用户认证表）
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
	)
	if err != nil {
		return err
	}

	log.Println("✅ 数据库表迁移完成 - 共迁移23个表（包含7个通知模块表和5个认证表）")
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
