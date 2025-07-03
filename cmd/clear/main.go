package main

import (
	"fmt"
	"log"

	"patent-api/api/service"
	"patent-api/config"
)

func main() {
	fmt.Println("🗑️  开始清空数据库和文件...")

	// 初始化数据库
	db, err := config.InitDB()
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	// 创建服务
	noticeService := service.NewNoticeService(db)

	// 清空数据库和文件
	err = noticeService.ClearDatabaseAndFiles()
	if err != nil {
		log.Printf("清空失败: %v", err)
	} else {
		fmt.Println("✅ 数据库和文件清空成功")
	}
}
