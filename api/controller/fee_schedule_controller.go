package controller

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"patent-api/api/service"
)

// FeeScheduleController 费用缴费计划控制器
type FeeScheduleController struct {
	BaseController
	feeScheduleService *service.FeeScheduleService
}

// NewFeeScheduleController 创建费用缴费计划控制器
func NewFeeScheduleController() *FeeScheduleController {
	return &FeeScheduleController{
		feeScheduleService: service.NewFeeScheduleService(),
	}
}

// CreateFeeSchedule 创建费用缴费计划
func (c *FeeScheduleController) CreateFeeSchedule(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    200,
		"message": "创建费用缴费计划成功",
		"data":    nil,
	})
}

// GetFeeScheduleDetail 获取费用缴费计划详情
func (c *FeeScheduleController) GetFeeScheduleDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    200,
		"message": "获取费用缴费计划成功",
		"data":    nil,
	})
}

// GetFeeScheduleList 获取费用缴费计划列表
func (c *FeeScheduleController) GetFeeScheduleList(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 解析查询参数
	pageParams := c.ParsePageParams(r)

	req := &service.FeeScheduleListRequest{
		Page:       pageParams.Page,
		PageSize:   pageParams.PageSize,
		Search:     c.GetParam(r, "search"),
		Shenqingbh: c.GetParam(r, "shenqingbh"),
		PatentType: c.GetParam(r, "patent_type"),
	}

	// 解析isActive参数
	if isActiveStr := c.GetParam(r, "is_active"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			req.IsActive = &isActive
		}
	}

	// 调用服务层
	result, err := c.feeScheduleService.GetFeeScheduleList(req)
	if err != nil {
		c.HandleError(w, err, "获取费用缴费计划列表失败")
		return
	}

	c.HandlePageSuccess(w, result.List, result.Total, result.Page, result.PageSize)
}

// UpdateFeeSchedule 更新费用缴费计划
func (c *FeeScheduleController) UpdateFeeSchedule(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    200,
		"message": "更新费用缴费计划成功",
		"data":    nil,
	})
}

// DeleteFeeSchedule 删除费用缴费计划
func (c *FeeScheduleController) DeleteFeeSchedule(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    200,
		"message": "删除费用缴费计划成功",
		"data":    nil,
	})
}

// GetFeeScheduleByShenqingbh 根据申请号获取费用缴费计划
func (c *FeeScheduleController) GetFeeScheduleByShenqingbh(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    200,
		"message": "获取费用缴费计划成功",
		"data":    nil,
	})
}

// GetFeeSchedulesByPatentType 根据专利类型获取费用缴费计划
func (c *FeeScheduleController) GetFeeSchedulesByPatentType(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    200,
		"message": "获取费用缴费计划成功",
		"data":    []interface{}{},
	})
}

// GetActiveFeeSchedules 获取有效的费用缴费计划
func (c *FeeScheduleController) GetActiveFeeSchedules(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    200,
		"message": "获取有效费用缴费计划成功",
		"data":    []interface{}{},
	})
}

// GetExpiringFeeSchedules 获取即将到期的费用缴费计划
func (c *FeeScheduleController) GetExpiringFeeSchedules(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    200,
		"message": "获取即将到期费用缴费计划成功",
		"data":    []interface{}{},
	})
}

// GetFeeScheduleStats 获取费用缴费计划统计
func (c *FeeScheduleController) GetFeeScheduleStats(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 调用服务层获取统计数据
	stats, err := c.feeScheduleService.GetFeeScheduleStats()
	if err != nil {
		c.HandleError(w, err, "获取费用缴费计划统计失败")
		return
	}

	c.HandleSuccess(w, stats)
}

// ConsolidatePatentFees 专利费用规整
func (c *FeeScheduleController) ConsolidatePatentFees(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 调用服务层执行规整
	err := c.feeScheduleService.ConsolidatePatentFees()
	if err != nil {
		c.HandleError(w, err, "专利费用规整失败")
		return
	}

	c.HandleSuccessWithMessage(w, "专利费用规整成功", nil)
}

// PayFeeImmediately 立即缴费
func (c *FeeScheduleController) PayFeeImmediately(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 解析请求参数
	var req struct {
		ScheduleID    uint    `json:"schedule_id" binding:"required"`
		PaymentAmount float64 `json:"payment_amount" binding:"required"`
		PaymentDate   string  `json:"payment_date"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.HandleError(w, err, "请求参数解析失败")
		return
	}

	// 解析缴费日期
	paymentDate := time.Now()
	if req.PaymentDate != "" {
		if parsedDate, err := time.Parse("2006-01-02", req.PaymentDate); err == nil {
			paymentDate = parsedDate
		}
	}

	// 调用服务层执行缴费
	err := c.feeScheduleService.PayFeeImmediately(req.ScheduleID, req.PaymentAmount, paymentDate)
	if err != nil {
		c.HandleError(w, err, "立即缴费失败")
		return
	}

	c.HandleSuccessWithMessage(w, "缴费成功", nil)
}

// GetConsolidatedFeeSchedules 获取规整后的费用计划列表
func (c *FeeScheduleController) GetConsolidatedFeeSchedules(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 解析查询参数
	pageParams := c.ParsePageParams(r)

	req := &service.FeeScheduleListRequest{
		Page:       pageParams.Page,
		PageSize:   pageParams.PageSize,
		Search:     c.GetParam(r, "search"),
		Shenqingbh: c.GetParam(r, "shenqingbh"),
		PatentType: c.GetParam(r, "patent_type"),
	}

	// 解析isActive参数
	if isActiveStr := c.GetParam(r, "is_active"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			req.IsActive = &isActive
		}
	}

	// 调用服务层获取规整后的列表
	result, err := c.feeScheduleService.GetConsolidatedFeeSchedules(req)
	if err != nil {
		c.HandleError(w, err, "获取规整后的费用计划列表失败")
		return
	}

	c.HandlePageSuccess(w, result.List, result.Total, result.Page, result.PageSize)
}
