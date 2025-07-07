package examples

import (
	"fmt"
	"log"
	"patent-api/api/service"
	"patent-api/internal/model"
	"strings"
	"time"

	"gorm.io/gorm"
)

// NotificationExamples 通知模块使用示例
type NotificationExamples struct {
	notificationService *service.NotificationService
}

// NewNotificationExamples 创建示例实例
func NewNotificationExamples(db *gorm.DB) *NotificationExamples {
	return &NotificationExamples{
		notificationService: service.NewNotificationService(db),
	}
}

// Example1_CreateSingleNotification 示例1: 创建单个通知
func (e *NotificationExamples) Example1_CreateSingleNotification() {
	fmt.Println("=== 示例1: 创建单个邮件通知 ===")

	// 创建邮件通知请求
	req := &service.CreateNotificationRequest{
		SHENQINGBH:   "202012345678.9",
		FeeRecordID:  123,
		Type:         model.NotificationTypeEmail,
		Priority:     model.NotificationPriorityNormal,
		Recipient:    "user@example.com",
		Subject:      "专利缴费提醒",
		Content:      "您的专利即将到期，请及时缴费。",
		TemplateCode: "fee_reminder_email",
		TemplateVars: map[string]interface{}{
			"recipient_name": "张三",
			"patent_title":   "一种新型发明专利",
			"shenqingbh":     "202012345678.9",
			"fee_type":       "第3年年费",
			"fee_amount":     "1200.00",
			"due_date":       "2024-12-25",
			"remaining_days": "5",
		},
	}

	notification, err := e.notificationService.CreateNotification(req)
	if err != nil {
		log.Printf("创建通知失败: %v", err)
		return
	}

	fmt.Printf("✅ 通知创建成功 - ID: %d, 类型: %s, 收件人: %s\n",
		notification.ID, notification.Type, notification.Recipient)
}

// Example2_CreateBatchNotifications 示例2: 批量创建通知
func (e *NotificationExamples) Example2_CreateBatchNotifications() {
	fmt.Println("=== 示例2: 批量创建多渠道通知 ===")

	// 准备批量通知数据
	notifications := []service.CreateNotificationRequest{
		{
			SHENQINGBH:   "202012345678.9",
			Type:         model.NotificationTypeEmail,
			Recipient:    "user1@example.com",
			TemplateCode: "fee_reminder_email",
			TemplateVars: map[string]interface{}{
				"recipient_name": "张三",
				"patent_title":   "发明专利A",
				"fee_amount":     "1200.00",
			},
		},
		{
			SHENQINGBH:   "202012345678.9",
			Type:         model.NotificationTypeSMS,
			Recipient:    "13800138000",
			TemplateCode: "fee_reminder_sms",
			TemplateVars: map[string]interface{}{
				"shenqingbh":     "202012345678.9",
				"fee_type":       "年费",
				"fee_amount":     "1200",
				"due_date":       "12-25",
				"remaining_days": "5",
			},
		},
		{
			SHENQINGBH:   "202012345678.9",
			Type:         model.NotificationTypeSystem,
			Recipient:    "user_id_123",
			TemplateCode: "fee_reminder_system",
			TemplateVars: map[string]interface{}{
				"patent_title":   "发明专利A",
				"shenqingbh":     "202012345678.9",
				"fee_type":       "年费",
				"fee_amount":     "1200.00",
				"due_date":       "2024-12-25",
				"remaining_days": "5",
			},
		},
	}

	// 批量创建请求
	batchReq := &service.BatchNotificationRequest{
		BatchID:       fmt.Sprintf("batch_%d", time.Now().Unix()),
		Priority:      model.NotificationPriorityHigh,
		ScheduledTime: timePtr(time.Now().Add(5 * time.Minute)), // 5分钟后发送
		Notifications: notifications,
	}

	result, err := e.notificationService.CreateBatchNotification(batchReq)
	if err != nil {
		log.Printf("批量创建通知失败: %v", err)
		return
	}

	fmt.Printf("✅ 批量通知创建成功 - 批次ID: %s, 数量: %d\n",
		batchReq.BatchID, len(result))

	// 显示创建的通知详情
	for i, notification := range result {
		fmt.Printf("  %d. ID: %d, 类型: %s, 收件人: %s\n",
			i+1, notification.ID, notification.Type, notification.Recipient)
	}
}

// Example3_SendImmediateNotification 示例3: 立即发送通知
func (e *NotificationExamples) Example3_SendImmediateNotification() {
	fmt.Println("=== 示例3: 创建并立即发送通知 ===")

	// 创建立即发送的通知
	req := &service.CreateNotificationRequest{
		SHENQINGBH:    "202012345679.0",
		Type:          model.NotificationTypeSystem,
		Priority:      model.NotificationPriorityUrgent,
		Recipient:     "admin",
		Subject:       "紧急缴费提醒",
		Content:       "专利202012345679.0即将到期，请立即处理！",
		ScheduledTime: timePtr(time.Now()), // 立即发送
	}

	notification, err := e.notificationService.CreateNotification(req)
	if err != nil {
		log.Printf("创建通知失败: %v", err)
		return
	}

	fmt.Printf("✅ 通知创建成功 - ID: %d\n", notification.ID)

	// 立即发送
	err = e.notificationService.SendNotification(notification.ID)
	if err != nil {
		log.Printf("发送通知失败: %v", err)
		return
	}

	fmt.Printf("✅ 通知发送成功 - ID: %d\n", notification.ID)
}

// Example4_QueryNotifications 示例4: 查询通知列表
func (e *NotificationExamples) Example4_QueryNotifications() {
	fmt.Println("=== 示例4: 查询通知列表 ===")

	// 查询最近的邮件通知
	req := &service.NotificationListRequest{
		Page:     1,
		PageSize: 10,
		Type:     model.NotificationTypeEmail,
		Status:   model.NotificationStatusSent,
	}

	result, err := e.notificationService.GetNotificationList(req)
	if err != nil {
		log.Printf("查询通知列表失败: %v", err)
		return
	}

	fmt.Printf("✅ 查询结果 - 总数: %d, 当前页: %d条\n", result.Total, len(result.List))

	// 显示通知列表
	for i, notification := range result.List {
		fmt.Printf("  %d. ID: %d, 类型: %s, 状态: %s, 收件人: %s, 创建时间: %s\n",
			i+1, notification.ID, notification.Type, notification.Status,
			notification.Recipient, notification.CreatedAt.Format("2006-01-02 15:04:05"))
	}
}

// Example5_GetNotificationStats 示例5: 获取通知统计
func (e *NotificationExamples) Example5_GetNotificationStats() {
	fmt.Println("=== 示例5: 获取通知统计信息 ===")

	stats, err := e.notificationService.GetNotificationStats()
	if err != nil {
		log.Printf("获取统计信息失败: %v", err)
		return
	}

	fmt.Printf("✅ 通知统计信息:\n")
	fmt.Printf("  📊 总发送数: %d\n", stats.TotalSent)
	fmt.Printf("  ✅ 成功数: %d\n", stats.TotalSuccess)
	fmt.Printf("  ❌ 失败数: %d\n", stats.TotalFailed)
	fmt.Printf("  ⏳ 待发送: %d\n", stats.TotalPending)
	fmt.Printf("  📈 成功率: %.2f%%\n", stats.SuccessRate)
	fmt.Printf("  📅 最近24小时: %d\n", stats.Recent24Hours)
	fmt.Printf("  📆 最近一周: %d\n", stats.RecentWeek)

	// 按类型统计
	fmt.Printf("  📋 按类型统计:\n")
	for notifyType, count := range stats.ByType {
		fmt.Printf("    %s: %d\n", notifyType, count)
	}

	// 按状态统计
	fmt.Printf("  📊 按状态统计:\n")
	for status, count := range stats.ByStatus {
		fmt.Printf("    %s: %d\n", status, count)
	}
}

// Example6_ProcessQueue 示例6: 处理通知队列
func (e *NotificationExamples) Example6_ProcessQueue() {
	fmt.Println("=== 示例6: 手动处理通知队列 ===")

	err := e.notificationService.ProcessQueue()
	if err != nil {
		log.Printf("处理队列失败: %v", err)
		return
	}

	fmt.Printf("✅ 通知队列处理完成\n")
}

// Example7_CreateFeeReminder 示例7: 创建缴费提醒（兼容接口）
func (e *NotificationExamples) Example7_CreateFeeReminder() {
	fmt.Println("=== 示例7: 创建缴费提醒（兼容原有接口）===")

	err := e.notificationService.CreateFeeReminder(
		"202012345680.1",               // 申请号
		456,                            // 费用记录ID
		"email",                        // 提醒类型
		time.Now().Add(7*24*time.Hour), // 7天后提醒
		"您的专利即将到期，请及时缴费。", // 提醒内容
	)

	if err != nil {
		log.Printf("创建缴费提醒失败: %v", err)
		return
	}

	fmt.Printf("✅ 缴费提醒创建成功\n")
}

// Example8_CompleteWorkflow 示例8: 完整的通知工作流
func (e *NotificationExamples) Example8_CompleteWorkflow() {
	fmt.Println("=== 示例8: 完整的专利缴费通知工作流 ===")

	// 模拟专利即将到期的场景
	patents := []struct {
		shenqingbh string
		title      string
		dueDate    time.Time
		feeAmount  string
		recipient  string
		phone      string
	}{
		{
			shenqingbh: "202012345681.2",
			title:      "智能手机充电技术",
			dueDate:    time.Now().Add(7 * 24 * time.Hour),
			feeAmount:  "1500.00",
			recipient:  "tech@company.com",
			phone:      "13800138001",
		},
		{
			shenqingbh: "202012345682.3",
			title:      "新型材料制备方法",
			dueDate:    time.Now().Add(3 * 24 * time.Hour),
			feeAmount:  "2000.00",
			recipient:  "material@company.com",
			phone:      "13800138002",
		},
	}

	for i, patent := range patents {
		fmt.Printf("\n🔄 处理专利 %d: %s\n", i+1, patent.title)

		// 计算剩余天数
		remainingDays := int(patent.dueDate.Sub(time.Now()).Hours() / 24)

		// 准备模板变量
		templateVars := map[string]interface{}{
			"recipient_name": "专利负责人",
			"patent_title":   patent.title,
			"shenqingbh":     patent.shenqingbh,
			"fee_type":       "年费",
			"fee_amount":     patent.feeAmount,
			"due_date":       patent.dueDate.Format("2006-01-02"),
			"remaining_days": fmt.Sprintf("%d", remainingDays),
		}

		// 根据剩余天数确定优先级和通知类型
		var priority model.NotificationPriority
		var notificationTypes []model.NotificationType

		if remainingDays <= 1 {
			priority = model.NotificationPriorityUrgent
			notificationTypes = []model.NotificationType{
				model.NotificationTypeEmail,
				model.NotificationTypeSMS,
				model.NotificationTypeSystem,
			}
		} else if remainingDays <= 3 {
			priority = model.NotificationPriorityHigh
			notificationTypes = []model.NotificationType{
				model.NotificationTypeEmail,
				model.NotificationTypeSMS,
			}
		} else {
			priority = model.NotificationPriorityNormal
			notificationTypes = []model.NotificationType{
				model.NotificationTypeEmail,
			}
		}

		// 创建多渠道通知
		var notifications []service.CreateNotificationRequest

		for _, notifyType := range notificationTypes {
			var recipient string
			var templateCode string

			switch notifyType {
			case model.NotificationTypeEmail:
				recipient = patent.recipient
				templateCode = "fee_reminder_email"
			case model.NotificationTypeSMS:
				recipient = patent.phone
				templateCode = "fee_reminder_sms"
			case model.NotificationTypeSystem:
				recipient = "system_user"
				templateCode = "fee_reminder_system"
			}

			notifications = append(notifications, service.CreateNotificationRequest{
				SHENQINGBH:   patent.shenqingbh,
				Type:         notifyType,
				Priority:     priority,
				Recipient:    recipient,
				TemplateCode: templateCode,
				TemplateVars: templateVars,
			})
		}

		// 批量创建通知
		batchReq := &service.BatchNotificationRequest{
			BatchID:       fmt.Sprintf("patent_%s_%d", patent.shenqingbh, time.Now().Unix()),
			Priority:      priority,
			ScheduledTime: timePtr(time.Now().Add(1 * time.Minute)), // 1分钟后发送
			Notifications: notifications,
		}

		result, err := e.notificationService.CreateBatchNotification(batchReq)
		if err != nil {
			log.Printf("❌ 创建通知失败: %v", err)
			continue
		}

		fmt.Printf("  ✅ 创建了 %d 个通知，批次ID: %s\n", len(result), batchReq.BatchID)
		fmt.Printf("  📋 优先级: %s, 剩余天数: %d\n", priority, remainingDays)
	}

	fmt.Printf("\n🎉 完整工作流执行完成！\n")
}

// RunAllExamples 运行所有示例
func (e *NotificationExamples) RunAllExamples() {
	fmt.Println("🚀 开始运行通知模块示例...")
	fmt.Println(strings.Repeat("=", 60))

	// 依次运行所有示例
	e.Example1_CreateSingleNotification()
	fmt.Println()

	e.Example2_CreateBatchNotifications()
	fmt.Println()

	e.Example3_SendImmediateNotification()
	fmt.Println()

	e.Example4_QueryNotifications()
	fmt.Println()

	e.Example5_GetNotificationStats()
	fmt.Println()

	e.Example6_ProcessQueue()
	fmt.Println()

	e.Example7_CreateFeeReminder()
	fmt.Println()

	e.Example8_CompleteWorkflow()

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("✅ 所有示例运行完成！")
}

// 辅助函数
func timePtr(t time.Time) *time.Time {
	return &t
}

// 使用示例：
//
// func main() {
//     // 假设已经初始化了数据库连接
//     db := initDatabase()
//
//     // 创建示例实例
//     examples := NewNotificationExamples(db)
//
//     // 运行所有示例
//     examples.RunAllExamples()
//
//     // 或者运行单个示例
//     // examples.Example1_CreateSingleNotification()
// }
