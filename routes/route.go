package routes

import (
	"net/http"
	"patent-api/api/controller"
	"patent-api/api/dao"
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

	// 创建费用管理控制器
	customerController := controller.NewCustomerController()
	agentController := controller.NewAgentController()

	// 创建通知控制器
	notificationService := service.NewNotificationService(db)
	notificationController := controller.NewNotificationController(notificationService)
	templateController := controller.NewTemplateController(notificationService)

	// 创建通知书提醒控制器
	noticeReminderService := service.NewNoticeReminderService(db)
	noticeReminderController := controller.NewNoticeReminderController(noticeReminderService)

	// 创建统一提醒控制器
	unifiedReminderDAO := dao.NewUnifiedReminderDAO(db)
	notificationDAO := dao.NewNotificationDAO(db)
	noticeDAO := dao.NewNoticeDAO(db)
	feeScheduleDAO := dao.NewFeeScheduleDAO()
	unifiedReminderService := service.NewUnifiedReminderService(unifiedReminderDAO, notificationDAO, noticeDAO, feeScheduleDAO)
	unifiedReminderController := controller.NewUnifiedReminderController(unifiedReminderService)

	// 创建其他费用管理控制器
	feeRecordController := controller.NewFeeRecordController()
	feeCalculationRuleController := controller.NewFeeCalculationRuleController()
	feeScheduleController := controller.NewFeeScheduleController()
	feeReminderController := controller.NewFeeReminderController(db)

	// 首页接口 - 放在最后以避免路由冲突
	http.HandleFunc("/", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// 只处理根路径请求
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		html := "请访问api路径接口"
		w.Write([]byte(html))
	}))

	// 健康检查接口
	http.HandleFunc("/health", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","message":"服务运行正常"}`))
	}))

	// 认证相关接口 - 放在最前面
	http.HandleFunc("/api/auth/login", middleware.CORSMiddleware(authController.Login))
	http.HandleFunc("/api/auth/logout", middleware.CORSMiddleware(authController.Logout))
	http.HandleFunc("/api/auth/me", middleware.CORSMiddleware(authController.GetCurrentUser))
	http.HandleFunc("/api/auth/refresh", middleware.CORSMiddleware(authController.RefreshToken))
	http.HandleFunc("/api/auth/change-password", middleware.CORSMiddleware(authController.ChangePassword))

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
	http.HandleFunc("/api/fee-schedule/consolidate", middleware.CORSMiddleware(feeScheduleController.ConsolidatePatentFees))
	http.HandleFunc("/api/fee-schedule/pay-immediately", middleware.CORSMiddleware(feeScheduleController.PayFeeImmediately))
	http.HandleFunc("/api/fee-schedule/consolidated-list", middleware.CORSMiddleware(feeScheduleController.GetConsolidatedFeeSchedules))

	// 缴费提醒记录管理接口
	http.HandleFunc("/api/fee-reminder/create", middleware.CORSMiddleware(feeReminderController.CreateFeeReminder))
	http.HandleFunc("/api/fee-reminder/list", middleware.CORSMiddleware(feeReminderController.GetFeeReminderList))
	http.HandleFunc("/api/fee-reminder/detail", middleware.CORSMiddleware(feeReminderController.GetFeeReminderDetail))
	http.HandleFunc("/api/fee-reminder/update", middleware.CORSMiddleware(feeReminderController.UpdateFeeReminder))
	http.HandleFunc("/api/fee-reminder/by-shenqingbh", middleware.CORSMiddleware(feeReminderController.GetFeeRemindersByShenqingbh))
	http.HandleFunc("/api/fee-reminder/pending", middleware.CORSMiddleware(feeReminderController.GetPendingFeeReminders))
	http.HandleFunc("/api/fee-reminder/mark-sent", middleware.CORSMiddleware(feeReminderController.MarkFeeReminderAsSent))
	http.HandleFunc("/api/fee-reminder/stats", middleware.CORSMiddleware(feeReminderController.GetFeeReminderStats))

	// 通知书管理接口
	http.HandleFunc("/api/notice/upload", middleware.CORSMiddleware(noticeController.UploadZip))
	http.HandleFunc("/api/notice/list", middleware.CORSMiddleware(noticeController.GetNoticeList))
	http.HandleFunc("/api/notice/list-with-details", middleware.CORSMiddleware(noticeController.GetNoticeListWithDetails))
	http.HandleFunc("/api/notice/detail", middleware.CORSMiddleware(noticeController.GetNoticeDetail))
	http.HandleFunc("/api/notice/stats", middleware.CORSMiddleware(noticeController.GetNoticeStats))
	http.HandleFunc("/api/notice/expired", middleware.CORSMiddleware(noticeController.GetExpiredNotices))
	http.HandleFunc("/api/notice/expired/stats", middleware.CORSMiddleware(noticeController.GetExpiredNoticesStats))
	http.HandleFunc("/api/notice/update-status", middleware.CORSMiddleware(noticeController.UpdateNoticeStatus))
	http.HandleFunc("/api/notice/delete", middleware.CORSMiddleware(noticeController.DeleteNotice))
	http.HandleFunc("/api/notice/batch-update-status", middleware.CORSMiddleware(noticeController.BatchUpdateStatus))
	http.HandleFunc("/api/notice/batch-delete", middleware.CORSMiddleware(noticeController.BatchDeleteNotice))
	http.HandleFunc("/api/notice/batch-process", middleware.CORSMiddleware(noticeController.BatchProcessNotice))
	http.HandleFunc("/api/notice/preview", middleware.CORSMiddleware(noticeController.GetNoticePreview))
	http.HandleFunc("/api/notice/preview-new", middleware.CORSMiddleware(noticeController.GetNoticePreviewNew))
	http.HandleFunc("/api/notice/file/", middleware.CORSMiddleware(noticeController.ServeFile))
	http.HandleFunc("/api/notice/file-preview", middleware.CORSMiddleware(noticeController.GetFilePreview))

	// 费用提醒相关接口
	http.HandleFunc("/api/notice/fee-reminders", middleware.CORSMiddleware(noticeController.GetNoticesWithFeeReminders))
	http.HandleFunc("/api/notice/fee-reminders/upcoming", middleware.CORSMiddleware(noticeController.GetUpcomingFeeReminders))
	http.HandleFunc("/api/notice/fee-reminders/update", middleware.CORSMiddleware(noticeController.UpdateFeeReminderInfo))
	http.HandleFunc("/api/notice/fee-reminders/stats", middleware.CORSMiddleware(noticeController.GetFeeReminderStats))
	http.HandleFunc("/api/notice/fee-reminders/batch-update", middleware.CORSMiddleware(noticeController.BatchUpdateFeeReminders))

	// 距离缴费日天数相关接口
	http.HandleFunc("/api/notice/next-fee-due-days/update", middleware.CORSMiddleware(noticeController.UpdateNextFeeDueDays))
	http.HandleFunc("/api/notice/next-fee-due-days/batch-update", middleware.CORSMiddleware(noticeController.BatchUpdateNextFeeDueDays))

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

	// 通知书提醒管理接口
	http.HandleFunc("/api/notice-reminder/create", middleware.CORSMiddleware(noticeReminderController.CreateNoticeReminder))
	http.HandleFunc("/api/notice-reminder/rules", middleware.CORSMiddleware(noticeReminderController.GetNoticeReminderRules))
	http.HandleFunc("/api/notice-reminder/rule/update/", middleware.CORSMiddleware(noticeReminderController.UpdateNoticeReminderRule))
	http.HandleFunc("/api/notice-reminder/rule/delete/", middleware.CORSMiddleware(noticeReminderController.DeleteNoticeReminderRule))
	http.HandleFunc("/api/notice-reminder/process", middleware.CORSMiddleware(noticeReminderController.ProcessNoticeReminders))
	http.HandleFunc("/api/notice-reminder/initialize-rules", middleware.CORSMiddleware(noticeReminderController.InitializeDefaultRules))
	http.HandleFunc("/api/notice-reminder/stats", middleware.CORSMiddleware(noticeReminderController.GetNoticeReminderStats))
	http.HandleFunc("/api/notice-reminder/search", middleware.CORSMiddleware(noticeReminderController.SearchNoticeReminderRules))
	http.HandleFunc("/api/notice-reminder/rule/", middleware.CORSMiddleware(noticeReminderController.GetNoticeReminderRuleByID))
	http.HandleFunc("/api/notice-reminder/rules/by-type", middleware.CORSMiddleware(noticeReminderController.GetRulesByReminderType))
	http.HandleFunc("/api/notice-reminder/rules/by-priority", middleware.CORSMiddleware(noticeReminderController.GetRulesByPriority))

	// 统一提醒规则管理接口 - 使用精确匹配避免路由冲突
	http.HandleFunc("/api/unified-reminders/rules/init", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/unified-reminders/rules/init" {
			unifiedReminderController.InitializeDefaultRules(w, r)
		} else {
			http.NotFound(w, r)
		}
	}))
	http.HandleFunc("/api/unified-reminders/rules/active", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/unified-reminders/rules/active" {
			unifiedReminderController.GetActiveRules(w, r)
		} else {
			http.NotFound(w, r)
		}
	}))
	http.HandleFunc("/api/unified-reminders/rules/type/", middleware.CORSMiddleware(unifiedReminderController.GetRulesByType))
	http.HandleFunc("/api/unified-reminders/rules/create", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/unified-reminders/rules/create" {
			unifiedReminderController.CreateRule(w, r)
		} else {
			http.NotFound(w, r)
		}
	}))
	http.HandleFunc("/api/unified-reminders/rules/update/", middleware.CORSMiddleware(unifiedReminderController.UpdateRule))
	http.HandleFunc("/api/unified-reminders/rules/delete/", middleware.CORSMiddleware(unifiedReminderController.DeleteRule))
	http.HandleFunc("/api/unified-reminders/rules/", middleware.CORSMiddleware(unifiedReminderController.GetRuleByID))
	http.HandleFunc("/api/unified-reminders/rules", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/unified-reminders/rules" {
			unifiedReminderController.GetAllRules(w, r)
		} else {
			http.NotFound(w, r)
		}
	}))

	// 统一提醒系统接口
	// 1. 精确匹配列表
	http.HandleFunc("/api/unified-reminders", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/unified-reminders" {
			unifiedReminderController.GetReminderList(w, r)
		} else {
			http.NotFound(w, r)
		}
	}))
	// 2. 兜底匹配详情、ID等
	http.HandleFunc("/api/unified-reminders/", middleware.CORSMiddleware(unifiedReminderController.GetReminderByID))
	http.HandleFunc("/api/unified-reminders/generate/fee", middleware.CORSMiddleware(unifiedReminderController.GenerateFeeReminders))
	http.HandleFunc("/api/unified-reminders/generate/notice", middleware.CORSMiddleware(unifiedReminderController.GenerateNoticeReminders))
	http.HandleFunc("/api/unified-reminders/process", middleware.CORSMiddleware(unifiedReminderController.ProcessPendingReminders))
	http.HandleFunc("/api/unified-reminders/shenqingbh/", middleware.CORSMiddleware(unifiedReminderController.GetRemindersByShenqingbh))
	http.HandleFunc("/api/unified-reminders/create", middleware.CORSMiddleware(unifiedReminderController.CreateReminder))
	http.HandleFunc("/api/unified-reminders/update/", middleware.CORSMiddleware(unifiedReminderController.UpdateReminderStatus))
	http.HandleFunc("/api/unified-reminders/delete/", middleware.CORSMiddleware(unifiedReminderController.DeleteReminder))

}
