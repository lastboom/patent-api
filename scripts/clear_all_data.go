package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"patent-api/config"
	"patent-api/internal/model"

	"gorm.io/gorm"
)

// clearAllData 清除所有数据库记录和附件文件
func clearAllData() error {
	log.Println("🚨 开始清除所有数据库记录和附件文件...")

	// 1. 初始化数据库连接
	db, err := config.InitDB()
	if err != nil {
		return fmt.Errorf("初始化数据库连接失败: %v", err)
	}

	// 2. 清空所有数据表
	log.Println("🗑️  清空数据库表...")
	tables := []interface{}{
		// 核心通知书相关表
		&model.PatentNotice{},
		&model.PatentAttachment{},
		&model.NoticeDetail{},
		&model.XMLFileInfo{},

		// 费用相关表
		&model.PatentFeeRecord{},
		&model.PatentFeeSchedule{},
		&model.FeeReminder{},

		// 业务关系表
		&model.PatentCustomer{},
		&model.PatentAgent{},
		&model.PatentBusiness{},
		&model.PatentMediaFile{},

		// 通知模块相关表
		&model.NotificationTemplate{},
		&model.NotificationConfig{},
		&model.NotificationRule{},
		&model.NotificationRecord{},
		&model.NotificationSubscription{},
		&model.NotificationQueue{},
		&model.NotificationStatistics{},

		// 用户认证相关表
		&model.User{},
		&model.UserSession{},
		&model.UserLoginLog{},
		&model.Permission{},
		&model.RolePermission{},
	}

	// 获取清理前的统计信息
	var beforeStats []TableStats
	for _, table := range tables {
		stats := getTableStats(db, table)
		beforeStats = append(beforeStats, stats)
	}

	// 清空表数据
	for _, table := range tables {
		if err := db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(table).Error; err != nil {
			log.Printf("❌ 清空表失败: %v", err)
		}
	}

	log.Println("✅ 数据库表清理完成")

	// 3. 清理附件文件目录
	log.Println("🗑️  清理附件文件...")

	// 要清理的目录列表
	dirsToClean := []string{
		"uploads",
		"logs",
		"output",
	}

	var deletedFiles int
	var deletedDirs int
	var totalSize int64

	for _, dir := range dirsToClean {
		if size, files, dirs, err := cleanDirectory(dir); err != nil {
			log.Printf("⚠️  清理目录 %s 失败: %v", dir, err)
		} else {
			totalSize += size
			deletedFiles += files
			deletedDirs += dirs
			log.Printf("✅ 清理目录 %s 完成 - 文件: %d, 目录: %d, 大小: %s",
				dir, files, dirs, formatSize(size))
		}
	}

	// 4. 重新创建必要的目录结构
	log.Println("📁 重新创建目录结构...")
	dirsToCreate := []string{
		"uploads",
		"uploads/extracted",
		"logs",
		"output",
	}

	for _, dir := range dirsToCreate {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Printf("❌ 创建目录 %s 失败: %v", dir, err)
		} else {
			log.Printf("✅ 创建目录: %s", dir)
		}
	}

	// 5. 打印清理统计信息
	log.Println("\n" + strings.Repeat("=", 60))
	log.Println("📊 清理统计信息")
	log.Println(strings.Repeat("=", 60))

	log.Println("🗂️  数据库表清理统计:")
	for _, stats := range beforeStats {
		log.Printf("  - %s: %d 条记录", stats.TableName, stats.Count)
	}

	log.Println("\n📁 文件清理统计:")
	log.Printf("  - 删除文件: %d 个", deletedFiles)
	log.Printf("  - 删除目录: %d 个", deletedDirs)
	log.Printf("  - 释放空间: %s", formatSize(totalSize))

	log.Println("\n✅ 所有数据清理完成！")
	log.Println(strings.Repeat("=", 60))

	return nil
}

// TableStats 表统计信息
type TableStats struct {
	TableName string
	Count     int64
}

// getTableStats 获取表统计信息
func getTableStats(db *gorm.DB, table interface{}) TableStats {
	var count int64
	db.Model(table).Count(&count)

	// 获取表名
	tableName := "unknown"
	if tn, ok := table.(interface{ TableName() string }); ok {
		tableName = tn.TableName()
	}

	return TableStats{
		TableName: tableName,
		Count:     count,
	}
}

// cleanDirectory 清理目录
func cleanDirectory(dirPath string) (int64, int, int, error) {
	var totalSize int64
	var fileCount int
	var dirCount int

	// 检查目录是否存在
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		return 0, 0, 0, nil
	}

	// 计算目录大小和文件数量
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略错误，继续处理
		}

		if !info.IsDir() {
			totalSize += info.Size()
			fileCount++
		} else if path != dirPath {
			dirCount++
		}

		return nil
	})

	if err != nil {
		log.Printf("计算目录大小失败: %v", err)
	}

	// 删除目录
	if err := os.RemoveAll(dirPath); err != nil {
		return 0, 0, 0, fmt.Errorf("删除目录失败: %v", err)
	}

	return totalSize, fileCount, dirCount, nil
}

// formatSize 格式化文件大小
func formatSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)

	if bytes >= GB {
		return fmt.Sprintf("%.2f GB", float64(bytes)/GB)
	} else if bytes >= MB {
		return fmt.Sprintf("%.2f MB", float64(bytes)/MB)
	} else if bytes >= KB {
		return fmt.Sprintf("%.2f KB", float64(bytes)/KB)
	}
	return fmt.Sprintf("%d bytes", bytes)
}

// confirmClearance 确认清理操作
func confirmClearance() bool {
	fmt.Print("\n🚨 警告：此操作将清除所有数据库记录和附件文件，且无法恢复！\n")
	fmt.Print("确认要继续吗？输入 'YES' 确认，其他任何输入将取消操作: ")

	var input string
	fmt.Scanln(&input)

	return input == "YES"
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	fmt.Println("🧹 专利通知书系统数据清理工具")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("⏰ 当前时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))

	// 确认清理操作
	if !confirmClearance() {
		fmt.Println("❌ 操作已取消")
		return
	}

	// 执行清理
	if err := clearAllData(); err != nil {
		log.Fatalf("❌ 清理操作失败: %v", err)
	}

	fmt.Println("\n🎉 清理操作完成！系统已重置为初始状态。")
}
