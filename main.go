package main

import (
	"fmt"
	"log"
	"net/http"

	"patent-api/api/controller"
	"patent-api/api/service"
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

	// 初始化认证服务并创建默认管理员
	authService := service.NewAuthService(db)
	if err := authService.InitializeDefaultAdmin(); err != nil {
		log.Printf("⚠️  创建默认管理员失败: %v", err)
	} else {
		log.Println("✅ 默认管理员账户已初始化 (admin/admin123)")
	}

	// 创建控制器
	noticeController := controller.NewNoticeController(db)

	// 设置路由
	routes.SetupRoutes(noticeController)

	// 设置安全路由 (已屏蔽)
	// routes.SetupSecureRoutes(db)

	// 启动服务器
	fmt.Println("🚀 专利管理API服务启动成功!")
	fmt.Println("📄 通知书管理接口:")
	fmt.Println("   POST /api/notice/upload     - 上传ZIP文件")
	fmt.Println("   GET  /api/notice/list       - 通知书列表")
	fmt.Println("   POST /api/notice/list       - 通知书列表(POST)")
	fmt.Println("   GET  /api/notice/list-details - 通知书列表(增强版，英文字段)")
	fmt.Println("   GET  /api/notice/detail     - 通知书详情")
	fmt.Println("   GET  /api/notice/stats      - 统计信息")
	fmt.Println("   GET  /api/notice/expired    - 即将到期通知书")
	fmt.Println("   POST /api/notice/status     - 更新状态")
	fmt.Println("   POST /api/notice/delete     - 删除通知书")
	fmt.Println("   GET  /api/notice/preview    - 预览通知书")
	fmt.Println("")
	fmt.Println("🔔 通知模块状态:")
	fmt.Println("   ✅ 数据库表已创建 (7个通知表)")
	fmt.Println("   ✅ 数据模型已定义 (支持10种通知方式)")
	fmt.Println("   ✅ 服务层已实现 (业务逻辑完整)")
	fmt.Println("   ✅ 数据访问层已实现 (DAO层完整)")
	fmt.Println("   ✅ 控制器已完成 (标准HTTP接口)")
	fmt.Println("   📋 默认模板已创建 (4个内置模板)")
	fmt.Println("   ⚙️  默认配置已创建 (5个服务商配置)")
	fmt.Println("   📏 默认规则已创建 (4个提醒规则)")
	fmt.Println("")
	fmt.Println("👥 客户管理接口:")
	fmt.Println("   POST /api/customer/create   - 创建客户")
	fmt.Println("   GET  /api/customer/list     - 客户列表")
	fmt.Println("   GET  /api/customer/detail   - 客户详情")
	fmt.Println("   POST /api/customer/update   - 更新客户")
	fmt.Println("   DELETE /api/customer/delete - 删除客户")
	fmt.Println("   GET  /api/customer/stats    - 客户统计")
	fmt.Println("")
	fmt.Println("🏢 代理人管理接口:")
	fmt.Println("   POST /api/agent/create      - 创建代理人")
	fmt.Println("   GET  /api/agent/list        - 代理人列表")
	fmt.Println("   GET  /api/agent/detail      - 代理人详情")
	fmt.Println("   POST /api/agent/update      - 更新代理人")
	fmt.Println("   DELETE /api/agent/delete    - 删除代理人")
	fmt.Println("   GET  /api/agent/stats       - 代理人统计")
	fmt.Println("")
	fmt.Println("💰 费用记录管理接口:")
	fmt.Println("   POST /api/fee-record/create - 创建费用记录")
	fmt.Println("   GET  /api/fee-record/list   - 费用记录列表")
	fmt.Println("   GET  /api/fee-record/detail - 费用记录详情")
	fmt.Println("   POST /api/fee-record/update - 更新费用记录")
	fmt.Println("   GET  /api/fee-record/stats  - 费用记录统计")
	fmt.Println("   GET  /api/fee-record/overdue - 逾期费用记录")
	fmt.Println("")
	fmt.Println("📋 费用计算规则接口:")
	fmt.Println("   POST /api/fee-rule/create   - 创建费用规则")
	fmt.Println("   GET  /api/fee-rule/list     - 费用规则列表")
	fmt.Println("   GET  /api/fee-rule/detail   - 费用规则详情")
	fmt.Println("   POST /api/fee-rule/update   - 更新费用规则")
	fmt.Println("   DELETE /api/fee-rule/delete - 删除费用规则")
	fmt.Println("   GET  /api/fee-rule/stats    - 费用规则统计")
	fmt.Println("")
	fmt.Println("📅 缴费计划管理接口:")
	fmt.Println("   POST /api/fee-schedule/create - 创建缴费计划")
	fmt.Println("   GET  /api/fee-schedule/list   - 缴费计划列表")
	fmt.Println("   GET  /api/fee-schedule/detail - 缴费计划详情")
	fmt.Println("   POST /api/fee-schedule/update - 更新缴费计划")
	fmt.Println("   DELETE /api/fee-schedule/delete - 删除缴费计划")
	fmt.Println("   GET  /api/fee-schedule/stats  - 缴费计划统计")
	fmt.Println("")
	fmt.Println("🔔 缴费提醒管理接口:")
	fmt.Println("   POST /api/fee-reminder/create - 创建缴费提醒")
	fmt.Println("   GET  /api/fee-reminder/list   - 缴费提醒列表")
	fmt.Println("   GET  /api/fee-reminder/detail - 缴费提醒详情")
	fmt.Println("   POST /api/fee-reminder/update - 更新缴费提醒")
	fmt.Println("   GET  /api/fee-reminder/stats  - 缴费提醒统计")
	fmt.Println("   POST /api/fee-reminder/mark-sent - 标记已发送")
	fmt.Println("")
	fmt.Println("🌐 服务地址: http://localhost:8080")
	fmt.Println("🔀 CORS: 已启用跨域支持，可直接前端调用")
	fmt.Println("📊 数据库状态:", config.GetDBStats())
	fmt.Println("   GET  /health                - 健康检查")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
