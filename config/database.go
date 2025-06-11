package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"patent-api/internal/model"
)

var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB() (*gorm.DB, error) {
	// 从环境变量读取数据库配置
	dbHost := getEnv("DB_HOST", "127.0.0.1")
	dbPort := getEnv("DB_PORT", "3306")
	dbUser := getEnv("DB_USER", "root")
	dbPassword := getEnv("DB_PASSWORD", "A100s200")
	dbName := getEnv("DB_NAME", "patents")

	// 构建DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	// 设置GORM配置
	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		// 禁用外键约束
		DisableForeignKeyConstraintWhenMigrating: true,
	}

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), config)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %v", err)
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
	log.Println("✅ 数据库连接成功")

	// 自动迁移数据库表
	if err := autoMigrate(db); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %v", err)
	}

	return db, nil
}

// autoMigrate 自动迁移数据库表
func autoMigrate(db *gorm.DB) error {
	log.Println("🔄 开始数据库表迁移...")

	// 迁移所有模型 - 对应数据库的10个表
	err := db.AutoMigrate(
		// 核心通知书相关表 (统一版本)
		&model.PatentNotice{},     // patent_notices
		&model.PatentAttachment{}, // patent_attachments
		&model.NoticeDetail{},     // notice_details

		// 费用相关表
		&model.PatentFeeRecord{},   // patent_fee_records
		&model.PatentFeeSchedule{}, // patent_fee_schedules
		&model.FeeReminder{},       // fee_reminders

		// 业务关系表
		&model.PatentCustomer{},  // patent_customers
		&model.PatentAgent{},     // patent_agents
		&model.PatentBusiness{},  // patent_business
		&model.PatentMediaFile{}, // patent_media_files
	)
	if err != nil {
		return err
	}

	log.Println("✅ 数据库表迁移完成 - 共迁移10个表")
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
