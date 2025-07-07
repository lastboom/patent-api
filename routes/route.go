package routes

import (
	"net/http"
	"patent-api/api/controller"
	"patent-api/api/service"
	"patent-api/config"
	"patent-api/middleware"
)

// SetupRoutes 设置所有路由
func SetupRoutes(noticeController *controller.NoticeController) {
	// 创建认证服务和控制器
	db := config.GetDB()
	authService := service.NewAuthService(db)
	authController := controller.NewAuthController(authService)

	// 认证相关接口 - 放在最前面
	http.HandleFunc("/api/auth/login", middleware.CORSMiddleware(authController.Login))
	http.HandleFunc("/api/auth/logout", middleware.CORSMiddleware(authController.Logout))
	http.HandleFunc("/api/auth/me", middleware.CORSMiddleware(authController.GetCurrentUser))
	http.HandleFunc("/api/auth/refresh", middleware.CORSMiddleware(authController.RefreshToken))
	http.HandleFunc("/api/auth/change-password", middleware.CORSMiddleware(authController.ChangePassword))

	// 创建费用管理控制器
	customerController := controller.NewCustomerController()
	agentController := controller.NewAgentController()

	// 创建通知控制器
	notificationService := service.NewNotificationService(db)
	notificationController := controller.NewNotificationController(notificationService)
	templateController := controller.NewTemplateController(notificationService)

	// 客户管理接口
	http.HandleFunc("/api/customer/create", middleware.CORSMiddleware(customerController.CreateCustomer))
	http.HandleFunc("/api/customer/list", middleware.CORSMiddleware(customerController.GetCustomerList))
	http.HandleFunc("/api/customer/detail", middleware.CORSMiddleware(customerController.GetCustomerByID))
	http.HandleFunc("/api/customer/update", middleware.CORSMiddleware(customerController.UpdateCustomer))
	http.HandleFunc("/api/customer/delete", middleware.CORSMiddleware(customerController.DeleteCustomer))
	http.HandleFunc("/api/customer/stats", middleware.CORSMiddleware(customerController.GetCustomerStats))
	http.HandleFunc("/api/customer/by-type", middleware.CORSMiddleware(customerController.GetCustomersByType))

	// 代理人管理接口
	http.HandleFunc("/api/agent/create", middleware.CORSMiddleware(agentController.CreateAgent))
	http.HandleFunc("/api/agent/list", middleware.CORSMiddleware(agentController.GetAgentList))
	http.HandleFunc("/api/agent/detail", middleware.CORSMiddleware(agentController.GetAgentByID))
	http.HandleFunc("/api/agent/update", middleware.CORSMiddleware(agentController.UpdateAgent))
	http.HandleFunc("/api/agent/delete", middleware.CORSMiddleware(agentController.DeleteAgent))
	http.HandleFunc("/api/agent/stats", middleware.CORSMiddleware(agentController.GetAgentStats))
	http.HandleFunc("/api/agent/by-agency", middleware.CORSMiddleware(agentController.GetAgentsByAgency))

	// 创建其他费用管理控制器
	feeRecordController := controller.NewFeeRecordController()
	feeCalculationRuleController := controller.NewFeeCalculationRuleController()
	feeScheduleController := controller.NewFeeScheduleController()
	feeReminderController := controller.NewFeeReminderController()

	// 专利费用记录管理接口
	http.HandleFunc("/api/fee-record/create", middleware.CORSMiddleware(feeRecordController.CreateFeeRecord))
	http.HandleFunc("/api/fee-record/list", middleware.CORSMiddleware(feeRecordController.GetFeeRecordList))
	http.HandleFunc("/api/fee-record/detail", middleware.CORSMiddleware(feeRecordController.GetFeeRecordDetail))
	http.HandleFunc("/api/fee-record/update", middleware.CORSMiddleware(feeRecordController.UpdateFeeRecord))
	http.HandleFunc("/api/fee-record/by-shenqingbh", middleware.CORSMiddleware(feeRecordController.GetFeeRecordsByShenqingbh))
	http.HandleFunc("/api/fee-record/overdue", middleware.CORSMiddleware(feeRecordController.GetOverdueFeeRecords))
	http.HandleFunc("/api/fee-record/stats", middleware.CORSMiddleware(feeRecordController.GetFeeRecordStats))

	// 费用计算规则管理接口
	http.HandleFunc("/api/fee-rule/create", middleware.CORSMiddleware(feeCalculationRuleController.CreateFeeCalculationRule))
	http.HandleFunc("/api/fee-rule/list", middleware.CORSMiddleware(feeCalculationRuleController.GetFeeCalculationRuleList))
	http.HandleFunc("/api/fee-rule/detail", middleware.CORSMiddleware(feeCalculationRuleController.GetFeeCalculationRuleDetail))
	http.HandleFunc("/api/fee-rule/update", middleware.CORSMiddleware(feeCalculationRuleController.UpdateFeeCalculationRule))
	http.HandleFunc("/api/fee-rule/delete", middleware.CORSMiddleware(feeCalculationRuleController.DeleteFeeCalculationRule))
	http.HandleFunc("/api/fee-rule/by-patent-type", middleware.CORSMiddleware(feeCalculationRuleController.GetFeeCalculationRulesByPatentType))
	http.HandleFunc("/api/fee-rule/by-fee-type", middleware.CORSMiddleware(feeCalculationRuleController.GetFeeCalculationRulesByFeeType))
	http.HandleFunc("/api/fee-rule/active", middleware.CORSMiddleware(feeCalculationRuleController.GetActiveFeeCalculationRules))
	http.HandleFunc("/api/fee-rule/stats", middleware.CORSMiddleware(feeCalculationRuleController.GetFeeCalculationRuleStats))

	// 专利费用缴费计划管理接口
	http.HandleFunc("/api/fee-schedule/create", middleware.CORSMiddleware(feeScheduleController.CreateFeeSchedule))
	http.HandleFunc("/api/fee-schedule/list", middleware.CORSMiddleware(feeScheduleController.GetFeeScheduleList))
	http.HandleFunc("/api/fee-schedule/detail", middleware.CORSMiddleware(feeScheduleController.GetFeeScheduleDetail))
	http.HandleFunc("/api/fee-schedule/update", middleware.CORSMiddleware(feeScheduleController.UpdateFeeSchedule))
	http.HandleFunc("/api/fee-schedule/delete", middleware.CORSMiddleware(feeScheduleController.DeleteFeeSchedule))
	http.HandleFunc("/api/fee-schedule/by-shenqingbh", middleware.CORSMiddleware(feeScheduleController.GetFeeScheduleByShenqingbh))
	http.HandleFunc("/api/fee-schedule/by-patent-type", middleware.CORSMiddleware(feeScheduleController.GetFeeSchedulesByPatentType))
	http.HandleFunc("/api/fee-schedule/active", middleware.CORSMiddleware(feeScheduleController.GetActiveFeeSchedules))
	http.HandleFunc("/api/fee-schedule/expiring", middleware.CORSMiddleware(feeScheduleController.GetExpiringFeeSchedules))
	http.HandleFunc("/api/fee-schedule/stats", middleware.CORSMiddleware(feeScheduleController.GetFeeScheduleStats))

	// 缴费提醒记录管理接口
	http.HandleFunc("/api/fee-reminder/create", middleware.CORSMiddleware(feeReminderController.CreateFeeReminder))
	http.HandleFunc("/api/fee-reminder/list", middleware.CORSMiddleware(feeReminderController.GetFeeReminderList))
	http.HandleFunc("/api/fee-reminder/detail", middleware.CORSMiddleware(feeReminderController.GetFeeReminderDetail))
	http.HandleFunc("/api/fee-reminder/update", middleware.CORSMiddleware(feeReminderController.UpdateFeeReminder))
	http.HandleFunc("/api/fee-reminder/by-shenqingbh", middleware.CORSMiddleware(feeReminderController.GetFeeRemindersByShenqingbh))
	http.HandleFunc("/api/fee-reminder/pending", middleware.CORSMiddleware(feeReminderController.GetPendingFeeReminders))
	http.HandleFunc("/api/fee-reminder/mark-sent", middleware.CORSMiddleware(feeReminderController.MarkFeeReminderAsSent))
	http.HandleFunc("/api/fee-reminder/stats", middleware.CORSMiddleware(feeReminderController.GetFeeReminderStats))

	// 通知书相关接口 (应用CORS中间件)
	http.HandleFunc("/api/notice/upload", middleware.CORSMiddleware(noticeController.UploadZip))
	http.HandleFunc("/api/notice/list", middleware.CORSMiddleware(noticeController.GetNoticeList))
	http.HandleFunc("/api/notice/list-details", middleware.CORSMiddleware(noticeController.GetNoticeListWithDetails))
	http.HandleFunc("/api/notice/detail", middleware.CORSMiddleware(noticeController.GetNoticeDetail))
	http.HandleFunc("/api/notice/stats", middleware.CORSMiddleware(noticeController.GetNoticeStats))
	http.HandleFunc("/api/notice/expired", middleware.CORSMiddleware(noticeController.GetExpiredNotices))
	http.HandleFunc("/api/notice/status", middleware.CORSMiddleware(noticeController.UpdateNoticeStatus))
	http.HandleFunc("/api/notice/delete", middleware.CORSMiddleware(noticeController.DeleteNotice))
	http.HandleFunc("/api/notice/preview", middleware.CORSMiddleware(noticeController.GetNoticePreview))
	http.HandleFunc("/api/notice/preview-new", middleware.CORSMiddleware(noticeController.GetNoticePreviewNew))

	// 文件服务接口 - 新增
	http.HandleFunc("/api/files/serve", middleware.CORSMiddleware(noticeController.ServeFile))

	// 通知管理接口
	http.HandleFunc("/api/notification/create", middleware.CORSMiddleware(notificationController.CreateNotification))
	http.HandleFunc("/api/notification/batch-create", middleware.CORSMiddleware(notificationController.CreateBatchNotification))
	http.HandleFunc("/api/notification/send/", middleware.CORSMiddleware(notificationController.SendNotification))
	http.HandleFunc("/api/notification/list", middleware.CORSMiddleware(notificationController.GetNotificationList))
	http.HandleFunc("/api/notification/stats", middleware.CORSMiddleware(notificationController.GetNotificationStats))
	http.HandleFunc("/api/notification/process-queue", middleware.CORSMiddleware(notificationController.ProcessQueue))
	http.HandleFunc("/api/notification/fee-reminder", middleware.CORSMiddleware(notificationController.CreateFeeReminder))
	http.HandleFunc("/api/notification/patent/", middleware.CORSMiddleware(notificationController.GetNotificationsByPatent))
	http.HandleFunc("/api/notification/delete/", middleware.CORSMiddleware(notificationController.DeleteNotification))
	http.HandleFunc("/api/notification/read/", middleware.CORSMiddleware(notificationController.MarkAsRead))

	// 通知模板管理接口
	http.HandleFunc("/api/notification/template/list", middleware.CORSMiddleware(templateController.GetTemplateList))
	http.HandleFunc("/api/notification/template/create", middleware.CORSMiddleware(templateController.CreateTemplate))
	http.HandleFunc("/api/notification/template/update/", middleware.CORSMiddleware(templateController.UpdateTemplate))
	http.HandleFunc("/api/notification/template/delete/", middleware.CORSMiddleware(templateController.DeleteTemplate))

	// 首页接口 - 放在最后以避免路由冲突
	http.HandleFunc("/", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// 只处理根路径请求
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		html := `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>专利管理API - 接口文档</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: 'SF Pro Display', -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container {
            max-width: 1200px;
            margin: 0 auto;
            background: rgba(255, 255, 255, 0.95);
            border-radius: 20px;
            padding: 40px;
            box-shadow: 0 20px 60px rgba(0, 0, 0, 0.1);
            backdrop-filter: blur(10px);
        }
        .header {
            text-align: center;
            margin-bottom: 40px;
        }
        .title {
            font-size: 3em;
            font-weight: 700;
            background: linear-gradient(135deg, #667eea, #764ba2);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            margin-bottom: 10px;
        }
        .subtitle {
            font-size: 1.2em;
            color: #666;
            margin-bottom: 20px;
        }
        .badge {
            display: inline-block;
            background: linear-gradient(135deg, #ff6b6b, #ee5a24);
            color: white;
            padding: 8px 16px;
            border-radius: 25px;
            font-size: 0.9em;
            font-weight: 600;
        }
        .api-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
            gap: 20px;
            margin-top: 30px;
        }
        .api-card {
            background: white;
            border: 2px solid #f0f0f0;
            border-radius: 15px;
            padding: 20px;
            transition: all 0.3s ease;
        }
        .api-card:hover {
            border-color: #667eea;
            transform: translateY(-5px);
            box-shadow: 0 10px 30px rgba(102, 126, 234, 0.1);
        }
        .api-card h3 {
            color: #333;
            margin-bottom: 15px;
            font-size: 1.3em;
            display: flex;
            align-items: center;
        }
        .api-card h3::before {
            content: '🔗';
            margin-right: 10px;
            font-size: 1.2em;
        }
        .api-list {
            list-style: none;
        }
        .api-list li {
            margin-bottom: 8px;
            padding: 8px 12px;
            background: #f8f9fa;
            border-radius: 8px;
            font-family: 'Monaco', 'Menlo', monospace;
            font-size: 0.85em;
            transition: background 0.2s ease;
        }
        .api-list li:hover {
            background: #e3f2fd;
        }
        .method {
            color: #fff;
            padding: 2px 6px;
            border-radius: 4px;
            font-weight: bold;
            margin-right: 8px;
            font-size: 0.75em;
        }
        .get { background: #4caf50; }
        .post { background: #2196f3; }
        .put { background: #ff9800; }
        .delete { background: #f44336; }
        .endpoint {
            color: #333;
        }
        .description {
            color: #666;
            margin-left: 8px;
        }
        .stats {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        .stat-card {
            background: linear-gradient(135deg, #667eea, #764ba2);
            color: white;
            padding: 20px;
            border-radius: 15px;
            text-align: center;
        }
        .stat-number {
            font-size: 2.5em;
            font-weight: bold;
            margin-bottom: 5px;
        }
        .stat-label {
            font-size: 0.9em;
            opacity: 0.9;
        }
        .notification-badge {
            background: linear-gradient(135deg, #ff9800, #f57c00);
            color: white;
            padding: 4px 8px;
            border-radius: 12px;
            font-size: 0.7em;
            margin-left: 8px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1 class="title">专利管理API</h1>
            <p class="subtitle">专利通知书管理与缴费提醒系统</p>
            <span class="badge">v2.0</span>
            <span class="notification-badge">🔧 通知模块开发中</span>
        </div>
        
        <div class="stats">
            <div class="stat-card">
                <div class="stat-number">70+</div>
                <div class="stat-label">API接口</div>
            </div>
            <div class="stat-card">
                <div class="stat-number">18</div>
                <div class="stat-label">数据表</div>
            </div>
            <div class="stat-card">
                <div class="stat-number">10</div>
                <div class="stat-label">通知方式</div>
            </div>
            <div class="stat-card">
                <div class="stat-number">24/7</div>
                <div class="stat-label">服务可用</div>
            </div>
        </div>

        <div class="api-grid">
            <div class="api-card">
                <h3>📄 通知书管理</h3>
                <ul class="api-list">
                    <li><span class="method post">POST</span><span class="endpoint">/api/notice/upload</span><span class="description">上传ZIP文件</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/notice/list</span><span class="description">通知书列表</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/notice/detail</span><span class="description">通知书详情</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/notice/stats</span><span class="description">统计信息</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/notice/expired</span><span class="description">即将到期</span></li>
                    <li><span class="method post">POST</span><span class="endpoint">/api/notice/status</span><span class="description">更新状态</span></li>
                </ul>
            </div>

            <div class="api-card">
                <h3>🔔 通知管理 <span class="notification-badge">开发中</span></h3>
                <ul class="api-list">
                    <li><span class="method post">POST</span><span class="endpoint">/api/notification/create</span><span class="description">创建通知 (即将上线)</span></li>
                    <li><span class="method post">POST</span><span class="endpoint">/api/notification/batch-create</span><span class="description">批量创建 (即将上线)</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/notification/list</span><span class="description">通知列表 (即将上线)</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/notification/stats</span><span class="description">通知统计 (即将上线)</span></li>
                    <li><span class="method post">POST</span><span class="endpoint">/api/notification/fee-reminder</span><span class="description">缴费提醒 (即将上线)</span></li>
                    <li><span class="method post">POST</span><span class="endpoint">/api/notification/process-queue</span><span class="description">处理队列 (即将上线)</span></li>
                </ul>
            </div>

            <div class="api-card">
                <h3>👥 客户管理</h3>
                <ul class="api-list">
                    <li><span class="method post">POST</span><span class="endpoint">/api/customer/create</span><span class="description">创建客户</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/customer/list</span><span class="description">客户列表</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/customer/detail</span><span class="description">客户详情</span></li>
                    <li><span class="method post">POST</span><span class="endpoint">/api/customer/update</span><span class="description">更新客户</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/customer/stats</span><span class="description">客户统计</span></li>
                </ul>
            </div>

            <div class="api-card">
                <h3>🏢 代理人管理</h3>
                <ul class="api-list">
                    <li><span class="method post">POST</span><span class="endpoint">/api/agent/create</span><span class="description">创建代理人</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/agent/list</span><span class="description">代理人列表</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/agent/detail</span><span class="description">代理人详情</span></li>
                    <li><span class="method post">POST</span><span class="endpoint">/api/agent/update</span><span class="description">更新代理人</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/agent/stats</span><span class="description">代理人统计</span></li>
                </ul>
            </div>

            <div class="api-card">
                <h3>💰 费用记录</h3>
                <ul class="api-list">
                    <li><span class="method post">POST</span><span class="endpoint">/api/fee-record/create</span><span class="description">创建记录</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-record/list</span><span class="description">记录列表</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-record/detail</span><span class="description">记录详情</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-record/overdue</span><span class="description">逾期记录</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-record/stats</span><span class="description">费用统计</span></li>
                </ul>
            </div>

            <div class="api-card">
                <h3>📋 费用规则</h3>
                <ul class="api-list">
                    <li><span class="method post">POST</span><span class="endpoint">/api/fee-rule/create</span><span class="description">创建规则</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-rule/list</span><span class="description">规则列表</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-rule/detail</span><span class="description">规则详情</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-rule/active</span><span class="description">有效规则</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-rule/stats</span><span class="description">规则统计</span></li>
                </ul>
            </div>

            <div class="api-card">
                <h3>📅 缴费计划</h3>
                <ul class="api-list">
                    <li><span class="method post">POST</span><span class="endpoint">/api/fee-schedule/create</span><span class="description">创建计划</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-schedule/list</span><span class="description">计划列表</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-schedule/detail</span><span class="description">计划详情</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-schedule/expiring</span><span class="description">即将到期</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/fee-schedule/stats</span><span class="description">计划统计</span></li>
                </ul>
            </div>

            <div class="api-card">
                <h3>🔒 安全接口</h3>
                <ul class="api-list">
                    <li><span class="method post">POST</span><span class="endpoint">/api/secure/notice/upload</span><span class="description">安全上传</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/secure/notice/preview</span><span class="description">安全预览</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/secure/status</span><span class="description">安全状态</span></li>
                    <li><span class="method post">POST</span><span class="endpoint">/api/secure/files/encrypt</span><span class="description">文件加密</span></li>
                    <li><span class="method get">GET</span><span class="endpoint">/api/secure/health</span><span class="description">健康检查</span></li>
                </ul>
            </div>
        </div>

        <div style="text-align: center; margin-top: 40px; padding: 20px; background: #f8f9fa; border-radius: 15px;">
            <h3 style="color: #333; margin-bottom: 10px;">🌐 服务信息</h3>
            <p style="color: #666; margin-bottom: 5px;"><strong>服务地址:</strong> http://localhost:8080</p>
            <p style="color: #666; margin-bottom: 5px;"><strong>CORS:</strong> 已启用跨域支持</p>
            <p style="color: #666; margin-bottom: 5px;"><strong>数据库:</strong> SQLite (支持MySQL)</p>
            <p style="color: #666; margin-bottom: 15px;"><strong>通知方式:</strong> 邮件、短信、微信、系统、Webhook等</p>
            <a href="/health" style="background: linear-gradient(135deg, #667eea, #764ba2); color: white; padding: 10px 20px; border-radius: 25px; text-decoration: none; font-weight: 600;">健康检查</a>
        </div>
    </div>
</body>
</html>`

		w.Write([]byte(html))
	}))

	// 健康检查接口
	http.HandleFunc("/health", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","message":"服务运行正常"}`))
	}))
}
