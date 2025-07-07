package controller

import (
	"net/http"
	"patent-api/api/common"
	"patent-api/api/service"
	"patent-api/internal/model"
	"strconv"
	"strings"
	"time"
)

// NotificationController 通知控制器
type NotificationController struct {
	BaseController
	notificationService *service.NotificationService
}

// NewNotificationController 创建通知控制器实例
func NewNotificationController(notificationService *service.NotificationService) *NotificationController {
	return &NotificationController{
		notificationService: notificationService,
	}
}

// CreateNotification 创建单个通知
func (c *NotificationController) CreateNotification(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req service.CreateNotificationRequest
	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需字段
	if err := c.ValidateRequired(map[string]interface{}{
		"shenqingbh": req.SHENQINGBH,
		"type":       string(req.Type),
		"recipient":  req.Recipient,
		"content":    req.Content,
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	notification, err := c.notificationService.CreateNotification(&req)
	if err != nil {
		c.HandleError(w, err, "创建通知失败")
		return
	}

	c.HandleSuccessWithMessage(w, "创建通知成功", notification)
}

// CreateBatchNotification 创建批量通知
func (c *NotificationController) CreateBatchNotification(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req service.BatchNotificationRequest
	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需字段
	if len(req.Notifications) == 0 {
		common.WriteError(w, common.CodeValidationError, "通知列表不能为空")
		return
	}

	notifications, err := c.notificationService.CreateBatchNotification(&req)
	if err != nil {
		c.HandleError(w, err, "批量创建通知失败")
		return
	}

	c.HandleSuccessWithMessage(w, "批量创建通知成功", notifications)
}

// SendNotification 发送通知
func (c *NotificationController) SendNotification(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 从URL路径中提取ID
	path := strings.TrimPrefix(r.URL.Path, "/api/notification/send/")
	if path == "" {
		common.WriteError(w, common.CodeBadRequest, "通知ID不能为空")
		return
	}

	id, err := strconv.ParseUint(path, 10, 32)
	if err != nil {
		common.WriteError(w, common.CodeBadRequest, "无效的通知ID")
		return
	}

	err = c.notificationService.SendNotification(uint(id))
	if err != nil {
		c.HandleError(w, err, "发送通知失败")
		return
	}

	c.HandleSuccessWithMessage(w, "通知发送成功", nil)
}

// GetNotificationList 获取通知列表
func (c *NotificationController) GetNotificationList(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 解析分页参数
	pageParams := c.ParsePageParams(r)

	var req service.NotificationListRequest
	req.Page = pageParams.Page
	req.PageSize = pageParams.PageSize

	// 解析筛选参数
	req.SHENQINGBH = c.GetParam(r, "shenqingbh")
	req.Type = model.NotificationType(c.GetParam(r, "type"))
	req.Status = model.NotificationStatus(c.GetParam(r, "status"))
	req.Priority = model.NotificationPriority(c.GetParam(r, "priority"))
	req.Recipient = c.GetParam(r, "recipient")
	req.BatchID = c.GetParam(r, "batch_id")

	// 解析日期参数
	if startDate := c.GetParam(r, "start_date"); startDate != "" {
		if t, err := time.Parse("2006-01-02", startDate); err == nil {
			req.StartDate = &t
		}
	}
	if endDate := c.GetParam(r, "end_date"); endDate != "" {
		if t, err := time.Parse("2006-01-02", endDate); err == nil {
			// 设置为当天的23:59:59
			endOfDay := t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			req.EndDate = &endOfDay
		}
	}

	result, err := c.notificationService.GetNotificationList(&req)
	if err != nil {
		c.HandleError(w, err, "获取通知列表失败")
		return
	}

	c.HandlePageSuccess(w, result.List, result.Total, req.Page, req.PageSize)
}

// GetNotificationStats 获取通知统计
func (c *NotificationController) GetNotificationStats(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	stats, err := c.notificationService.GetNotificationStats()
	if err != nil {
		c.HandleError(w, err, "获取通知统计失败")
		return
	}

	c.HandleSuccessWithMessage(w, "获取通知统计成功", stats)
}

// ProcessQueue 处理通知队列
func (c *NotificationController) ProcessQueue(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	err := c.notificationService.ProcessQueue()
	if err != nil {
		c.HandleError(w, err, "处理通知队列失败")
		return
	}

	c.HandleSuccessWithMessage(w, "通知队列处理完成", nil)
}

// CreateFeeReminder 创建缴费提醒（兼容接口）
func (c *NotificationController) CreateFeeReminder(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req CreateFeeReminderRequest
	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需字段
	if err := c.ValidateRequired(map[string]interface{}{
		"shenqingbh":    req.SHENQINGBH,
		"fee_record_id": req.FeeRecordID,
		"reminder_type": req.ReminderType,
		"content":       req.Content,
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	err := c.notificationService.CreateFeeReminder(
		req.SHENQINGBH,
		req.FeeRecordID,
		req.ReminderType,
		req.ReminderDate,
		req.Content,
	)
	if err != nil {
		c.HandleError(w, err, "创建缴费提醒失败")
		return
	}

	c.HandleSuccessWithMessage(w, "缴费提醒创建成功", nil)
}

// GetNotificationsByPatent 根据申请号获取通知
func (c *NotificationController) GetNotificationsByPatent(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 从URL路径中提取申请号
	path := strings.TrimPrefix(r.URL.Path, "/api/notification/patent/")
	if path == "" {
		common.WriteError(w, common.CodeBadRequest, "申请号不能为空")
		return
	}

	// 使用列表查询获取指定申请号的通知
	req := &service.NotificationListRequest{
		SHENQINGBH: path,
		Page:       1,
		PageSize:   1000, // 获取所有记录
	}

	result, err := c.notificationService.GetNotificationList(req)
	if err != nil {
		c.HandleError(w, err, "获取通知记录失败")
		return
	}

	c.HandleSuccessWithMessage(w, "获取通知记录成功", result.List)
}

// DeleteNotification 删除通知
func (c *NotificationController) DeleteNotification(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"DELETE"}) {
		return
	}

	// 从URL路径中提取ID
	path := strings.TrimPrefix(r.URL.Path, "/api/notification/delete/")
	if path == "" {
		common.WriteError(w, common.CodeBadRequest, "通知ID不能为空")
		return
	}

	_, err := strconv.ParseUint(path, 10, 32)
	if err != nil {
		common.WriteError(w, common.CodeBadRequest, "无效的通知ID")
		return
	}

	// 删除功能待实现
	common.WriteError(w, common.CodeBusinessError, "删除功能待实现")
}

// MarkAsRead 标记为已读
func (c *NotificationController) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 从URL路径中提取ID
	path := strings.TrimPrefix(r.URL.Path, "/api/notification/read/")
	if path == "" {
		common.WriteError(w, common.CodeBadRequest, "通知ID不能为空")
		return
	}

	_, err := strconv.ParseUint(path, 10, 32)
	if err != nil {
		common.WriteError(w, common.CodeBadRequest, "无效的通知ID")
		return
	}

	// 标记已读功能待实现
	common.WriteError(w, common.CodeBusinessError, "标记已读功能待实现")
}

// CreateFeeReminderRequest 创建缴费提醒请求
type CreateFeeReminderRequest struct {
	SHENQINGBH   string    `json:"shenqingbh"`
	FeeRecordID  uint      `json:"fee_record_id"`
	ReminderType string    `json:"reminder_type"`
	ReminderDate time.Time `json:"reminder_date"`
	Content      string    `json:"content"`
}

// TemplateController 模板控制器
type TemplateController struct {
	BaseController
	notificationService *service.NotificationService
}

// NewTemplateController 创建模板控制器实例
func NewTemplateController(notificationService *service.NotificationService) *TemplateController {
	return &TemplateController{
		notificationService: notificationService,
	}
}

// GetTemplateList 获取模板列表
func (c *TemplateController) GetTemplateList(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 获取模板列表功能待实现
	common.WriteError(w, common.CodeBusinessError, "获取模板列表功能待实现")
}

// CreateTemplate 创建模板
func (c *TemplateController) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var template model.NotificationTemplate
	if err := c.ParseJSON(r, &template); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 创建模板功能待实现
	common.WriteError(w, common.CodeBusinessError, "创建模板功能待实现")
}

// UpdateTemplate 更新模板
func (c *TemplateController) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"PUT"}) {
		return
	}

	// 从URL路径中提取ID
	path := strings.TrimPrefix(r.URL.Path, "/api/notification/template/update/")
	if path == "" {
		common.WriteError(w, common.CodeBadRequest, "模板ID不能为空")
		return
	}

	id, err := strconv.ParseUint(path, 10, 32)
	if err != nil {
		common.WriteError(w, common.CodeBadRequest, "无效的模板ID")
		return
	}

	var template model.NotificationTemplate
	if err := c.ParseJSON(r, &template); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	template.ID = uint(id)

	// 更新模板功能待实现
	common.WriteError(w, common.CodeBusinessError, "更新模板功能待实现")
}

// DeleteTemplate 删除模板
func (c *TemplateController) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"DELETE"}) {
		return
	}

	// 从URL路径中提取ID
	path := strings.TrimPrefix(r.URL.Path, "/api/notification/template/delete/")
	if path == "" {
		common.WriteError(w, common.CodeBadRequest, "模板ID不能为空")
		return
	}

	_, err := strconv.ParseUint(path, 10, 32)
	if err != nil {
		common.WriteError(w, common.CodeBadRequest, "无效的模板ID")
		return
	}

	// 删除模板功能待实现
	common.WriteError(w, common.CodeBusinessError, "删除模板功能待实现")
}
