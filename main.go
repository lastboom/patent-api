package main

import (
	"fmt"
	"log"
	"net/http"

	"patent-api/api/controller"
	"patent-api/config"
	"patent-api/routes"
)

func main() {
	// 初始化数据库
	db, err := config.InitDB()
	if err != nil {
		log.Fatal("💥 数据库初始化失败:", err)
	}
	defer config.CloseDB()

	// 创建控制器
	noticeController := controller.NewNoticeController(db)

	// 设置路由
	routes.SetupRoutes(noticeController)

	// 启动服务器
	fmt.Println("🚀 专利管理API服务启动成功!")
	fmt.Println("📄 接口文档:")
	fmt.Println("   POST /api/notice/upload     - 上传ZIP文件")
	fmt.Println("   GET  /api/notice/list       - 通知书列表")
	fmt.Println("   POST /api/notice/list       - 通知书列表(POST)")
	fmt.Println("   GET  /api/notice/detail     - 通知书详情")
	fmt.Println("   GET  /api/notice/stats      - 统计信息")
	fmt.Println("   GET  /api/notice/expired    - 即将到期通知书")
	fmt.Println("   POST /api/notice/status     - 更新状态")
	fmt.Println("   POST /api/notice/delete     - 删除通知书")
	fmt.Println("   GET  /api/notice/preview    - 预览通知书")
	fmt.Println("   GET  /health                - 健康检查")
	fmt.Println("")
	fmt.Println("🌐 服务地址: http://localhost:8080")
	fmt.Println("🔀 CORS: 已启用跨域支持，可直接前端调用")
	fmt.Println("📊 数据库状态:", config.GetDBStats())

	log.Fatal(http.ListenAndServe(":8080", nil))
}
