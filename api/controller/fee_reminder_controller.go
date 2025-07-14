package controller

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"patent-api/api/dao"
	"patent-api/api/service"
	"patent-api/internal/model"

	"gorm.io/gorm"
)

// FeeReminderController 缴费提醒记录控制器
type FeeReminderController struct {
	BaseController
	feeReminderService *service.FeeReminderService
}

// NewFeeReminderController 创建缴费提醒记录控制器
func NewFeeReminderController(db *gorm.DB) *FeeReminderController {
	return &FeeReminderController{
		feeReminderService: service.NewFeeReminderService(db),
	}
}

// CreateFeeReminder 创建缴费提醒记录
func (c *FeeReminderController) CreateFeeReminder(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var reminder model.FeeReminder
	if err := c.ParseJSON(r, &reminder); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需字段
	if err := c.ValidateRequired(map[string]interface{}{
		"shenqingbh":    reminder.SHENQINGBH,
		"reminder_type": reminder.ReminderType,
		"reminder_date": reminder.ReminderDate,
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	if err := c.feeReminderService.CreateFeeReminder(&reminder); err != nil {
		c.HandleError(w, err, "创建缴费提醒记录失败")
		return
	}

	c.HandleSuccessWithMessage(w, "创建缴费提醒记录成功", reminder)
}

// GetFeeReminderList 获取缴费提醒记录列表
func (c *FeeReminderController) GetFeeReminderList(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	query := &dao.FeeReminderListQuery{
		Page:     1,
		PageSize: 20,
	}

	// 解析查询参数
	pageParams := c.ParsePageParams(r)
	query.Page = pageParams.Page
	query.PageSize = pageParams.PageSize

	query.SHENQINGBH = c.GetParam(r, "shenqingbh")
	query.ReminderType = c.GetParam(r, "reminder_type")

	// 解析is_sent参数
	if isSentStr := c.GetParam(r, "is_sent"); isSentStr != "" {
		if isSent, err := strconv.ParseBool(isSentStr); err == nil {
			query.IsSent = &isSent
		}
	}

	// 解析日期参数
	if startDateStr := c.GetParam(r, "start_date"); startDateStr != "" {
		if startDate, err := time.Parse("2006-01-02", startDateStr); err == nil {
			query.StartDate = &startDate
		}
	}

	if endDateStr := c.GetParam(r, "end_date"); endDateStr != "" {
		if endDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
			query.EndDate = &endDate
		}
	}

	result, err := c.feeReminderService.GetFeeReminderList(query)
	if err != nil {
		c.HandleError(w, err, "获取缴费提醒记录列表失败")
		return
	}

	c.HandlePageSuccess(w, result.List, result.Total, query.Page, query.PageSize)
}

// GetFeeReminderDetail 获取缴费提醒记录详情
func (c *FeeReminderController) GetFeeReminderDetail(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	idStr, err := c.GetRequiredParam(r, "id")
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	reminder, err := c.feeReminderService.GetFeeReminderByID(uint(id))
	if err != nil {
		c.HandleError(w, err, "获取缴费提醒记录详情失败")
		return
	}

	c.HandleSuccess(w, reminder)
}

// UpdateFeeReminder 更新缴费提醒记录
func (c *FeeReminderController) UpdateFeeReminder(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var reminder model.FeeReminder
	if err := c.ParseJSON(r, &reminder); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需字段
	if err := c.ValidateRequired(map[string]interface{}{
		"id":            reminder.ID,
		"shenqingbh":    reminder.SHENQINGBH,
		"reminder_type": reminder.ReminderType,
		"reminder_date": reminder.ReminderDate,
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	if err := c.feeReminderService.UpdateFeeReminder(&reminder); err != nil {
		c.HandleError(w, err, "更新缴费提醒记录失败")
		return
	}

	c.HandleSuccessWithMessage(w, "更新缴费提醒记录成功", reminder)
}

// GetFeeRemindersByShenqingbh 根据申请号获取缴费提醒记录
func (c *FeeReminderController) GetFeeRemindersByShenqingbh(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	shenqingbh, err := c.GetRequiredParam(r, "shenqingbh")
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	reminders, err := c.feeReminderService.GetFeeRemindersByShenqingbh(shenqingbh)
	if err != nil {
		c.HandleError(w, err, "获取缴费提醒记录失败")
		return
	}

	c.HandleSuccess(w, reminders)
}

// GetPendingFeeReminders 获取待发送的缴费提醒记录
func (c *FeeReminderController) GetPendingFeeReminders(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	reminders, err := c.feeReminderService.GetPendingFeeReminders()
	if err != nil {
		c.HandleError(w, err, "获取待发送缴费提醒记录失败")
		return
	}

	c.HandleSuccess(w, reminders)
}

// MarkFeeReminderAsSent 标记缴费提醒记录为已发送
func (c *FeeReminderController) MarkFeeReminderAsSent(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req struct {
		ID uint `json:"id"`
	}

	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	if req.ID == 0 {
		c.HandleValidationError(w, fmt.Errorf("ID不能为空"))
		return
	}

	if err := c.feeReminderService.MarkFeeReminderAsSent(req.ID); err != nil {
		c.HandleError(w, err, "标记缴费提醒记录为已发送失败")
		return
	}

	c.HandleSuccessWithMessage(w, "标记缴费提醒记录为已发送成功", nil)
}

// GetFeeReminderStats 获取缴费提醒记录统计
func (c *FeeReminderController) GetFeeReminderStats(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	stats, err := c.feeReminderService.GetFeeReminderStats()
	if err != nil {
		c.HandleError(w, err, "获取缴费提醒记录统计失败")
		return
	}

	c.HandleSuccess(w, stats)
}
