package controller

import (
	"net/http"
	"patent-api/api/service"
	"strconv"
)

// CustomerController 客户控制器
type CustomerController struct {
	BaseController
	customerService *service.CustomerService
}

// NewCustomerController 创建客户控制器实例
func NewCustomerController() *CustomerController {
	return &CustomerController{
		customerService: service.NewCustomerService(),
	}
}

// CreateCustomer 创建客户
func (c *CustomerController) CreateCustomer(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req service.CreateCustomerRequest
	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	customer, err := c.customerService.CreateCustomer(&req)
	if err != nil {
		c.HandleError(w, err, "创建客户失败")
		return
	}

	c.HandleSuccess(w, customer)
}

// GetCustomerByID 根据ID获取客户
func (c *CustomerController) GetCustomerByID(w http.ResponseWriter, r *http.Request) {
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

	customer, err := c.customerService.GetCustomerByID(uint(id))
	if err != nil {
		c.HandleError(w, err, "获取客户失败")
		return
	}

	c.HandleSuccess(w, customer)
}

// GetCustomerList 获取客户列表
func (c *CustomerController) GetCustomerList(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET", "POST"}) {
		return
	}

	var req service.CustomerListRequest
	pageParams := c.ParsePageParams(r)
	req.Page = pageParams.Page
	req.PageSize = pageParams.PageSize

	if r.Method == "POST" {
		// POST请求，从JSON中解析参数
		if err := c.ParseJSON(r, &req); err != nil {
			c.HandleValidationError(w, err)
			return
		}
	} else {
		// GET请求，从URL参数中解析
		req.Search = c.GetParam(r, "search")
	}

	response, err := c.customerService.GetCustomerList(&req)
	if err != nil {
		c.HandleError(w, err, "获取客户列表失败")
		return
	}

	c.HandlePageSuccess(w, response.List, response.Total, response.Page, response.PageSize)
}

// UpdateCustomer 更新客户
func (c *CustomerController) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req service.UpdateCustomerRequest
	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	customer, err := c.customerService.UpdateCustomer(&req)
	if err != nil {
		c.HandleError(w, err, "更新客户失败")
		return
	}

	c.HandleSuccess(w, customer)
}

// DeleteCustomer 删除客户
func (c *CustomerController) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"DELETE"}) {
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

	err = c.customerService.DeleteCustomer(uint(id))
	if err != nil {
		c.HandleError(w, err, "删除客户失败")
		return
	}

	c.HandleSuccessWithMessage(w, "客户删除成功", nil)
}

// GetCustomerStats 获取客户统计信息
func (c *CustomerController) GetCustomerStats(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	stats, err := c.customerService.GetCustomerStats()
	if err != nil {
		c.HandleError(w, err, "获取客户统计信息失败")
		return
	}

	c.HandleSuccess(w, stats)
}

// GetCustomersByType 根据类型获取客户列表
func (c *CustomerController) GetCustomersByType(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	customerType, err := c.GetRequiredParam(r, "type")
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	customers, err := c.customerService.GetCustomersByType(customerType)
	if err != nil {
		c.HandleError(w, err, "获取客户列表失败")
		return
	}

	c.HandleSuccess(w, customers)
}
