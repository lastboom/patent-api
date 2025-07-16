package controller

import (
	"fmt"
	"net/http"
	"patent-api/api/service"
	"patent-api/internal/model"
	"strconv"
	"strings"
)

// NoticeReminderController 通知书提醒控制器
type NoticeReminderController struct {
	BaseController
	noticeReminderService *service.NoticeReminderService
}

// NewNoticeReminderController 创建通知书提醒控制器实例
func NewNoticeReminderController(noticeReminderService *service.NoticeReminderService) *NoticeReminderController {
	return &NoticeReminderController{
		noticeReminderService: noticeReminderService,
	}
}

// CreateNoticeReminder 创建通知书提醒
func (c *NoticeReminderController) CreateNoticeReminder(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req service.NoticeReminderRequest
	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必填字段
	if req.NoticeCode == "" || req.NoticeName == "" || req.SHENQINGBH == "" || req.Recipient == "" {
		c.HandleValidationError(w, fmt.Errorf("通知书编码、通知书名称、申请号和接收人为必填项"))
		return
	}

	response, err := c.noticeReminderService.CreateNoticeReminder(&req)
	if err != nil {
		c.HandleError(w, err, "创建通知书提醒失败")
		return
	}

	c.HandleSuccess(w, response)
}

// GetNoticeReminderRules 获取通知书提醒规则列表
func (c *NoticeReminderController) GetNoticeReminderRules(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	rules, err := c.noticeReminderService.GetNoticeReminderRules()
	if err != nil {
		c.HandleError(w, err, "获取通知书提醒规则失败")
		return
	}

	c.HandleSuccess(w, rules)
}

// UpdateNoticeReminderRule 更新通知书提醒规则
func (c *NoticeReminderController) UpdateNoticeReminderRule(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"PUT", "POST"}) {
		return
	}

	// 从URL路径中获取ID
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 2 {
		c.HandleValidationError(w, fmt.Errorf("无效的URL路径"))
		return
	}

	idStr := pathParts[len(pathParts)-1]
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HandleValidationError(w, fmt.Errorf("无效的规则ID"))
		return
	}

	var rule struct {
		NoticeCode   string `json:"notice_code"`
		NoticeName   string `json:"notice_name"`
		ReminderType string `json:"reminder_type"`
		BaseMonths   int    `json:"base_months"`
		BaseDays     int    `json:"base_days"`
		IsActive     bool   `json:"is_active"`
		Priority     int    `json:"priority"`
		Description  string `json:"description"`
	}

	if err := c.ParseJSON(r, &rule); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 获取现有规则
	existingRule, err := c.noticeReminderService.GetNoticeReminderRuleByID(uint(id))
	if err != nil {
		c.HandleError(w, err, "规则不存在")
		return
	}

	// 更新字段
	if rule.NoticeCode != "" {
		existingRule.NoticeCode = rule.NoticeCode
	}
	if rule.NoticeName != "" {
		existingRule.NoticeName = rule.NoticeName
	}
	if rule.ReminderType != "" {
		existingRule.ReminderType = model.NoticeReminderType(rule.ReminderType)
	}
	existingRule.BaseMonths = rule.BaseMonths
	existingRule.BaseDays = rule.BaseDays
	existingRule.IsActive = rule.IsActive
	existingRule.Priority = rule.Priority
	if rule.Description != "" {
		existingRule.Description = rule.Description
	}

	if err := c.noticeReminderService.UpdateNoticeReminderRule(existingRule); err != nil {
		c.HandleError(w, err, "更新通知书提醒规则失败")
		return
	}

	c.HandleSuccess(w, existingRule)
}

// DeleteNoticeReminderRule 删除通知书提醒规则
func (c *NoticeReminderController) DeleteNoticeReminderRule(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"DELETE"}) {
		return
	}

	// 从URL路径中获取ID
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 2 {
		c.HandleValidationError(w, fmt.Errorf("无效的URL路径"))
		return
	}

	idStr := pathParts[len(pathParts)-1]
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HandleValidationError(w, fmt.Errorf("无效的规则ID"))
		return
	}

	if err := c.noticeReminderService.DeleteNoticeReminderRule(uint(id)); err != nil {
		c.HandleError(w, err, "删除通知书提醒规则失败")
		return
	}

	c.HandleSuccess(w, nil)
}

// ProcessNoticeReminders 处理通知书提醒
func (c *NoticeReminderController) ProcessNoticeReminders(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	if err := c.noticeReminderService.ProcessNoticeReminders(); err != nil {
		c.HandleError(w, err, "处理通知书提醒失败")
		return
	}

	c.HandleSuccess(w, nil)
}

// InitializeDefaultRules 初始化默认规则
func (c *NoticeReminderController) InitializeDefaultRules(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	if err := c.noticeReminderService.InitializeDefaultRules(); err != nil {
		c.HandleError(w, err, "初始化默认规则失败")
		return
	}

	c.HandleSuccess(w, nil)
}

// GetNoticeReminderStats 获取通知书提醒统计
func (c *NoticeReminderController) GetNoticeReminderStats(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	stats, err := c.noticeReminderService.GetNoticeReminderStats()
	if err != nil {
		c.HandleError(w, err, "获取通知书提醒统计失败")
		return
	}

	c.HandleSuccess(w, stats)
}

// SearchNoticeReminderRules 搜索通知书提醒规则
func (c *NoticeReminderController) SearchNoticeReminderRules(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	keyword := c.GetParam(r, "keyword")
	reminderType := c.GetParam(r, "reminder_type")
	isActiveStr := c.GetParam(r, "is_active")

	var isActive *bool
	if isActiveStr != "" {
		if isActiveStr == "true" {
			active := true
			isActive = &active
		} else if isActiveStr == "false" {
			active := false
			isActive = &active
		}
	}

	rules, err := c.noticeReminderService.SearchNoticeReminderRules(keyword, model.NoticeReminderType(reminderType), isActive)
	if err != nil {
		c.HandleError(w, err, "搜索通知书提醒规则失败")
		return
	}

	c.HandleSuccess(w, rules)
}

// GetNoticeReminderRuleByID 根据ID获取通知书提醒规则
func (c *NoticeReminderController) GetNoticeReminderRuleByID(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 从URL路径中获取ID
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 2 {
		c.HandleValidationError(w, fmt.Errorf("无效的URL路径"))
		return
	}

	idStr := pathParts[len(pathParts)-1]
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HandleValidationError(w, fmt.Errorf("无效的规则ID"))
		return
	}

	rule, err := c.noticeReminderService.GetNoticeReminderRuleByID(uint(id))
	if err != nil {
		c.HandleError(w, err, "规则不存在")
		return
	}

	c.HandleSuccess(w, rule)
}

// GetRulesByReminderType 根据提醒类型获取规则
func (c *NoticeReminderController) GetRulesByReminderType(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	reminderType := c.GetParam(r, "reminder_type")
	if reminderType == "" {
		c.HandleValidationError(w, fmt.Errorf("缺少提醒类型参数"))
		return
	}

	rules, err := c.noticeReminderService.GetRulesByReminderType(model.NoticeReminderType(reminderType))
	if err != nil {
		c.HandleError(w, err, "获取规则失败")
		return
	}

	c.HandleSuccess(w, rules)
}

// GetRulesByPriority 根据优先级获取规则
func (c *NoticeReminderController) GetRulesByPriority(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	priorityStr := c.GetParam(r, "priority")
	if priorityStr == "" {
		c.HandleValidationError(w, fmt.Errorf("缺少优先级参数"))
		return
	}

	priority, err := strconv.Atoi(priorityStr)
	if err != nil {
		c.HandleValidationError(w, fmt.Errorf("无效的优先级参数"))
		return
	}

	rules, err := c.noticeReminderService.GetRulesByPriority(priority)
	if err != nil {
		c.HandleError(w, err, "获取规则失败")
		return
	}

	c.HandleSuccess(w, rules)
}
