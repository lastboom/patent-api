package controller

import (
	"net/http"
	"patent-api/api/service"
	"strconv"
)

// AgentController 代理人控制器
type AgentController struct {
	BaseController
	agentService *service.AgentService
}

// NewAgentController 创建代理人控制器实例
func NewAgentController() *AgentController {
	return &AgentController{
		agentService: service.NewAgentService(),
	}
}

// CreateAgent 创建代理人
func (c *AgentController) CreateAgent(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req service.CreateAgentRequest
	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	agent, err := c.agentService.CreateAgent(&req)
	if err != nil {
		c.HandleError(w, err, "创建代理人失败")
		return
	}

	c.HandleSuccess(w, agent)
}

// GetAgentByID 根据ID获取代理人
func (c *AgentController) GetAgentByID(w http.ResponseWriter, r *http.Request) {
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

	agent, err := c.agentService.GetAgentByID(uint(id))
	if err != nil {
		c.HandleError(w, err, "获取代理人失败")
		return
	}

	c.HandleSuccess(w, agent)
}

// GetAgentList 获取代理人列表
func (c *AgentController) GetAgentList(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET", "POST"}) {
		return
	}

	var req service.AgentListRequest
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

	response, err := c.agentService.GetAgentList(&req)
	if err != nil {
		c.HandleError(w, err, "获取代理人列表失败")
		return
	}

	c.HandlePageSuccess(w, response.List, response.Total, response.Page, response.PageSize)
}

// UpdateAgent 更新代理人
func (c *AgentController) UpdateAgent(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req service.UpdateAgentRequest
	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	agent, err := c.agentService.UpdateAgent(&req)
	if err != nil {
		c.HandleError(w, err, "更新代理人失败")
		return
	}

	c.HandleSuccess(w, agent)
}

// DeleteAgent 删除代理人
func (c *AgentController) DeleteAgent(w http.ResponseWriter, r *http.Request) {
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

	err = c.agentService.DeleteAgent(uint(id))
	if err != nil {
		c.HandleError(w, err, "删除代理人失败")
		return
	}

	c.HandleSuccessWithMessage(w, "代理人删除成功", nil)
}

// GetAgentStats 获取代理人统计信息
func (c *AgentController) GetAgentStats(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	stats, err := c.agentService.GetAgentStats()
	if err != nil {
		c.HandleError(w, err, "获取代理人统计信息失败")
		return
	}

	c.HandleSuccess(w, stats)
}

// GetAgentsByAgency 根据代理机构获取代理人列表
func (c *AgentController) GetAgentsByAgency(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	agencyName, err := c.GetRequiredParam(r, "agency")
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	agents, err := c.agentService.GetAgentsByAgency(agencyName)
	if err != nil {
		c.HandleError(w, err, "获取代理人列表失败")
		return
	}

	c.HandleSuccess(w, agents)
}
