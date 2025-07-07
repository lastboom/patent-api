package service

import (
	"fmt"
	"patent-api/api/dao"
	"patent-api/internal/model"
	"strings"
)

// AgentService 代理人服务
type AgentService struct {
	agentDAO *dao.AgentDAO
}

// NewAgentService 创建代理人服务实例
func NewAgentService() *AgentService {
	return &AgentService{
		agentDAO: dao.NewAgentDAO(),
	}
}

// CreateAgentRequest 创建代理人请求
type CreateAgentRequest struct {
	AgentName             string `json:"agent_name" binding:"required"`
	AgentCode             string `json:"agent_code"`
	AgencyName            string `json:"agency_name"`
	CustomerRelationships string `json:"customer_relationships"`
}

// UpdateAgentRequest 更新代理人请求
type UpdateAgentRequest struct {
	ID                    uint   `json:"id" binding:"required"`
	AgentName             string `json:"agent_name" binding:"required"`
	AgentCode             string `json:"agent_code"`
	AgencyName            string `json:"agency_name"`
	CustomerRelationships string `json:"customer_relationships"`
}

// AgentListRequest 代理人列表请求
type AgentListRequest struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"page_size" form:"page_size"`
	Search   string `json:"search" form:"search"`
}

// AgentListResponse 代理人列表响应
type AgentListResponse struct {
	List     []*model.PatentAgent `json:"list"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"page_size"`
}

// CreateAgent 创建代理人
func (s *AgentService) CreateAgent(req *CreateAgentRequest) (*model.PatentAgent, error) {
	// 验证代理人姓名不能为空
	if strings.TrimSpace(req.AgentName) == "" {
		return nil, fmt.Errorf("代理人姓名不能为空")
	}

	// 检查代理人姓名是否已存在
	existingAgent, err := s.agentDAO.GetAgentByName(req.AgentName)
	if err == nil && existingAgent != nil {
		return nil, fmt.Errorf("代理人姓名 '%s' 已存在", req.AgentName)
	}

	// 如果有代理人编码，检查是否重复
	if req.AgentCode != "" {
		existingAgent, err := s.agentDAO.GetAgentByCode(req.AgentCode)
		if err == nil && existingAgent != nil {
			return nil, fmt.Errorf("代理人编码 '%s' 已存在", req.AgentCode)
		}
	}

	// 创建代理人实体
	agent := &model.PatentAgent{
		AgentName:             strings.TrimSpace(req.AgentName),
		AgentCode:             req.AgentCode,
		AgencyName:            req.AgencyName,
		CustomerRelationships: req.CustomerRelationships,
	}

	// 保存到数据库
	err = s.agentDAO.CreateAgent(agent)
	if err != nil {
		return nil, fmt.Errorf("创建代理人失败: %v", err)
	}

	return agent, nil
}

// GetAgentByID 根据ID获取代理人
func (s *AgentService) GetAgentByID(id uint) (*model.PatentAgent, error) {
	if id == 0 {
		return nil, fmt.Errorf("代理人ID不能为空")
	}

	agent, err := s.agentDAO.GetAgentByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取代理人失败: %v", err)
	}

	return agent, nil
}

// GetAgentList 获取代理人列表
func (s *AgentService) GetAgentList(req *AgentListRequest) (*AgentListResponse, error) {
	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 1000 {
		req.PageSize = 1000
	}

	// 获取数据
	agents, total, err := s.agentDAO.GetAgentList(req.Page, req.PageSize, req.Search)
	if err != nil {
		return nil, fmt.Errorf("获取代理人列表失败: %v", err)
	}

	return &AgentListResponse{
		List:     agents,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// UpdateAgent 更新代理人
func (s *AgentService) UpdateAgent(req *UpdateAgentRequest) (*model.PatentAgent, error) {
	// 验证ID
	if req.ID == 0 {
		return nil, fmt.Errorf("代理人ID不能为空")
	}

	// 验证代理人姓名
	if strings.TrimSpace(req.AgentName) == "" {
		return nil, fmt.Errorf("代理人姓名不能为空")
	}

	// 获取现有代理人
	agent, err := s.agentDAO.GetAgentByID(req.ID)
	if err != nil {
		return nil, fmt.Errorf("代理人不存在: %v", err)
	}

	// 检查姓名是否与其他代理人重复
	if agent.AgentName != req.AgentName {
		existingAgent, err := s.agentDAO.GetAgentByName(req.AgentName)
		if err == nil && existingAgent != nil && existingAgent.ID != req.ID {
			return nil, fmt.Errorf("代理人姓名 '%s' 已被其他代理人使用", req.AgentName)
		}
	}

	// 检查编码是否与其他代理人重复
	if req.AgentCode != "" && agent.AgentCode != req.AgentCode {
		existingAgent, err := s.agentDAO.GetAgentByCode(req.AgentCode)
		if err == nil && existingAgent != nil && existingAgent.ID != req.ID {
			return nil, fmt.Errorf("代理人编码 '%s' 已被其他代理人使用", req.AgentCode)
		}
	}

	// 更新字段
	agent.AgentName = strings.TrimSpace(req.AgentName)
	agent.AgentCode = req.AgentCode
	agent.AgencyName = req.AgencyName
	agent.CustomerRelationships = req.CustomerRelationships

	// 保存更新
	err = s.agentDAO.UpdateAgent(agent)
	if err != nil {
		return nil, fmt.Errorf("更新代理人失败: %v", err)
	}

	return agent, nil
}

// DeleteAgent 删除代理人
func (s *AgentService) DeleteAgent(id uint) error {
	if id == 0 {
		return fmt.Errorf("代理人ID不能为空")
	}

	// 检查代理人是否存在
	_, err := s.agentDAO.GetAgentByID(id)
	if err != nil {
		return fmt.Errorf("代理人不存在: %v", err)
	}

	// 执行删除
	err = s.agentDAO.DeleteAgent(id)
	if err != nil {
		return fmt.Errorf("删除代理人失败: %v", err)
	}

	return nil
}

// GetAgentStats 获取代理人统计信息
func (s *AgentService) GetAgentStats() (map[string]interface{}, error) {
	stats, err := s.agentDAO.GetAgentStats()
	if err != nil {
		return nil, fmt.Errorf("获取代理人统计信息失败: %v", err)
	}
	return stats, nil
}

// GetAgentsByAgency 根据代理机构获取代理人列表
func (s *AgentService) GetAgentsByAgency(agencyName string) ([]*model.PatentAgent, error) {
	if agencyName == "" {
		return nil, fmt.Errorf("代理机构名称不能为空")
	}

	agents, err := s.agentDAO.GetAgentsByAgency(agencyName)
	if err != nil {
		return nil, fmt.Errorf("获取代理人列表失败: %v", err)
	}

	return agents, nil
}
