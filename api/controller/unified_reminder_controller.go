package controller

import (
	"encoding/json"
	"net/http"
	"patent-api/api/common"
	"patent-api/api/service"
	"patent-api/internal/model"
	"strconv"
	"strings"
)

// UnifiedReminderController 统一提醒控制器
type UnifiedReminderController struct {
	unifiedReminderService *service.UnifiedReminderService
}

// NewUnifiedReminderController 创建统一提醒控制器实例
func NewUnifiedReminderController(unifiedReminderService *service.UnifiedReminderService) *UnifiedReminderController {
	return &UnifiedReminderController{
		unifiedReminderService: unifiedReminderService,
	}
}

// CreateRule 创建提醒规则
func (c *UnifiedReminderController) CreateRule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	var rule model.UnifiedReminderRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		common.WriteError(w, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	if err := c.unifiedReminderService.CreateRule(&rule); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "创建提醒规则失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("创建提醒规则成功", rule))
}

// GetRuleByID 根据ID获取提醒规则
func (c *UnifiedReminderController) GetRuleByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 从URL路径中提取ID
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 4 {
		common.WriteError(w, http.StatusBadRequest, "无效的规则ID")
		return
	}

	idStr := pathParts[3]
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		common.WriteError(w, http.StatusBadRequest, "无效的规则ID: "+err.Error())
		return
	}

	rule, err := c.unifiedReminderService.GetRuleByID(uint(id))
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "获取提醒规则失败: "+err.Error())
		return
	}

	if rule == nil {
		common.WriteError(w, http.StatusNotFound, "提醒规则不存在")
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("获取提醒规则成功", rule))
}

// GetAllRules 获取所有提醒规则
func (c *UnifiedReminderController) GetAllRules(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	rules, err := c.unifiedReminderService.GetAllRules()
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "获取提醒规则失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("获取提醒规则成功", rules))
}

// GetActiveRules 获取活跃的提醒规则
func (c *UnifiedReminderController) GetActiveRules(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	rules, err := c.unifiedReminderService.GetActiveRules()
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "获取活跃提醒规则失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("获取活跃提醒规则成功", rules))
}

// GetRulesByType 根据提醒类型获取规则
func (c *UnifiedReminderController) GetRulesByType(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 从URL路径中提取类型
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 5 {
		common.WriteError(w, http.StatusBadRequest, "提醒类型不能为空")
		return
	}

	reminderType := pathParts[4]
	if reminderType == "" {
		common.WriteError(w, http.StatusBadRequest, "提醒类型不能为空")
		return
	}

	rules, err := c.unifiedReminderService.GetRulesByType(model.ReminderType(reminderType))
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "获取提醒规则失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("获取提醒规则成功", rules))
}

// UpdateRule 更新提醒规则
func (c *UnifiedReminderController) UpdateRule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 从URL路径中提取ID
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 4 {
		common.WriteError(w, http.StatusBadRequest, "无效的规则ID")
		return
	}

	idStr := pathParts[3]
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		common.WriteError(w, http.StatusBadRequest, "无效的规则ID: "+err.Error())
		return
	}

	var rule model.UnifiedReminderRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		common.WriteError(w, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	rule.ID = uint(id)
	if err := c.unifiedReminderService.UpdateRule(&rule); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "更新提醒规则失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("更新提醒规则成功", rule))
}

// DeleteRule 删除提醒规则
func (c *UnifiedReminderController) DeleteRule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 从URL路径中提取ID
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 4 {
		common.WriteError(w, http.StatusBadRequest, "无效的规则ID")
		return
	}

	idStr := pathParts[3]
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		common.WriteError(w, http.StatusBadRequest, "无效的规则ID: "+err.Error())
		return
	}

	if err := c.unifiedReminderService.DeleteRule(uint(id)); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "删除提醒规则失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("删除提醒规则成功", nil))
}

// InitializeDefaultRules 初始化默认规则
func (c *UnifiedReminderController) InitializeDefaultRules(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	if err := c.unifiedReminderService.InitializeDefaultRules(); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "初始化默认规则失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("初始化默认规则成功", nil))
}

// CreateReminder 创建提醒记录
func (c *UnifiedReminderController) CreateReminder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	var req model.ReminderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		common.WriteError(w, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	reminder, err := c.unifiedReminderService.CreateReminder(&req)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "创建提醒记录失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("创建提醒记录成功", reminder))
}

// GetReminderByID 根据ID获取提醒记录
func (c *UnifiedReminderController) GetReminderByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 从URL路径中提取ID
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		common.WriteError(w, http.StatusBadRequest, "无效的提醒ID")
		return
	}

	idStr := pathParts[2]
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		common.WriteError(w, http.StatusBadRequest, "无效的提醒ID: "+err.Error())
		return
	}

	reminder, err := c.unifiedReminderService.GetReminderByID(uint(id))
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "获取提醒记录失败: "+err.Error())
		return
	}

	if reminder == nil {
		common.WriteError(w, http.StatusNotFound, "提醒记录不存在")
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("获取提醒记录成功", reminder))
}

// GetRemindersByShenqingbh 根据申请号获取提醒记录
func (c *UnifiedReminderController) GetRemindersByShenqingbh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 从URL路径中提取申请号
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 4 {
		common.WriteError(w, http.StatusBadRequest, "申请号不能为空")
		return
	}

	shenqingbh := pathParts[3]
	if shenqingbh == "" {
		common.WriteError(w, http.StatusBadRequest, "申请号不能为空")
		return
	}

	reminders, err := c.unifiedReminderService.GetRemindersByShenqingbh(shenqingbh)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "获取提醒记录失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("获取提醒记录成功", reminders))
}

// GetReminderList 获取提醒记录列表
func (c *UnifiedReminderController) GetReminderList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 解析查询参数
	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	if page <= 0 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(query.Get("page_size"))
	if pageSize <= 0 {
		pageSize = 20
	}

	// 构建查询条件
	listQuery := &model.ReminderListQuery{
		Page:     page,
		PageSize: pageSize,
	}

	if shenqingbh := query.Get("shenqingbh"); shenqingbh != "" {
		listQuery.SHENQINGBH = shenqingbh
	}
	if reminderType := query.Get("reminder_type"); reminderType != "" {
		listQuery.ReminderType = model.ReminderType(reminderType)
	}
	if category := query.Get("category"); category != "" {
		listQuery.Category = model.ReminderCategory(category)
	}
	if priority := query.Get("priority"); priority != "" {
		listQuery.Priority = model.ReminderPriority(priority)
	}
	if status := query.Get("status"); status != "" {
		listQuery.Status = model.ReminderStatus(status)
	}

	result, err := c.unifiedReminderService.GetReminderList(listQuery)
	if err != nil {
		common.WriteError(w, http.StatusInternalServerError, "获取提醒记录失败: "+err.Error())
		return
	}

	// 构建响应数据
	response := map[string]interface{}{
		"list":  result.List,
		"total": result.Total,
		"page":  page,
		"size":  pageSize,
		"stats": result.Stats,
	}

	common.WriteJSON(w, common.SuccessWithMessage("获取提醒记录成功", response))
}

// UpdateReminderStatus 更新提醒状态
func (c *UnifiedReminderController) UpdateReminderStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 从URL路径中提取ID
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		common.WriteError(w, http.StatusBadRequest, "无效的提醒ID")
		return
	}

	idStr := pathParts[2]
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		common.WriteError(w, http.StatusBadRequest, "无效的提醒ID: "+err.Error())
		return
	}

	// 从查询参数获取状态
	status := r.URL.Query().Get("status")
	if status == "" {
		common.WriteError(w, http.StatusBadRequest, "状态不能为空")
		return
	}

	if err := c.unifiedReminderService.UpdateReminderStatus(uint(id), model.ReminderStatus(status)); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "更新提醒状态失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("更新提醒状态成功", nil))
}

// DeleteReminder 删除提醒记录
func (c *UnifiedReminderController) DeleteReminder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	// 从URL路径中提取ID
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		common.WriteError(w, http.StatusBadRequest, "无效的提醒ID")
		return
	}

	idStr := pathParts[2]
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		common.WriteError(w, http.StatusBadRequest, "无效的提醒ID: "+err.Error())
		return
	}

	if err := c.unifiedReminderService.DeleteReminder(uint(id)); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "删除提醒记录失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("删除提醒记录成功", nil))
}

// ProcessPendingReminders 处理待处理提醒
func (c *UnifiedReminderController) ProcessPendingReminders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	if err := c.unifiedReminderService.ProcessPendingReminders(); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "处理待处理提醒失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("处理待处理提醒成功", nil))
}

// GenerateFeeReminders 生成缴费提醒
func (c *UnifiedReminderController) GenerateFeeReminders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	if err := c.unifiedReminderService.GenerateFeeReminders(); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "生成缴费提醒失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("生成缴费提醒成功", nil))
}

// GenerateNoticeReminders 生成通知书提醒
func (c *UnifiedReminderController) GenerateNoticeReminders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		common.WriteError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}

	if err := c.unifiedReminderService.GenerateNoticeReminders(); err != nil {
		common.WriteError(w, http.StatusInternalServerError, "生成通知书提醒失败: "+err.Error())
		return
	}

	common.WriteJSON(w, common.SuccessWithMessage("生成通知书提醒成功", nil))
}
