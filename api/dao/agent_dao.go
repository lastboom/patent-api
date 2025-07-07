package dao

import (
	"fmt"
	"patent-api/config"
	"patent-api/internal/model"

	"gorm.io/gorm"
)

// AgentDAO 代理人信息数据访问对象
type AgentDAO struct {
	db *gorm.DB
}

// NewAgentDAO 创建代理人DAO实例
func NewAgentDAO() *AgentDAO {
	return &AgentDAO{
		db: config.GetDB(),
	}
}

// CreateAgent 创建代理人
func (dao *AgentDAO) CreateAgent(agent *model.PatentAgent) error {
	return dao.db.Create(agent).Error
}

// GetAgentByID 根据ID获取代理人
func (dao *AgentDAO) GetAgentByID(id uint) (*model.PatentAgent, error) {
	var agent model.PatentAgent
	err := dao.db.First(&agent, id).Error
	if err != nil {
		return nil, err
	}
	return &agent, nil
}

// GetAgentList 获取代理人列表
func (dao *AgentDAO) GetAgentList(page, pageSize int, search string) ([]*model.PatentAgent, int64, error) {
	var agents []*model.PatentAgent
	var total int64

	// 构建查询条件
	query := dao.db.Model(&model.PatentAgent{})
	if search != "" {
		query = query.Where("agent_name LIKE ? OR agent_code LIKE ? OR agency_name LIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	// 获取总数
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&agents).Error
	if err != nil {
		return nil, 0, err
	}

	return agents, total, nil
}

// UpdateAgent 更新代理人信息
func (dao *AgentDAO) UpdateAgent(agent *model.PatentAgent) error {
	return dao.db.Save(agent).Error
}

// DeleteAgent 删除代理人
func (dao *AgentDAO) DeleteAgent(id uint) error {
	return dao.db.Delete(&model.PatentAgent{}, id).Error
}

// GetAgentByName 根据代理人姓名获取代理人
func (dao *AgentDAO) GetAgentByName(agentName string) (*model.PatentAgent, error) {
	var agent model.PatentAgent
	err := dao.db.Where("agent_name = ?", agentName).First(&agent).Error
	if err != nil {
		return nil, err
	}
	return &agent, nil
}

// GetAgentByCode 根据代理人编码获取代理人
func (dao *AgentDAO) GetAgentByCode(agentCode string) (*model.PatentAgent, error) {
	var agent model.PatentAgent
	err := dao.db.Where("agent_code = ?", agentCode).First(&agent).Error
	if err != nil {
		return nil, err
	}
	return &agent, nil
}

// GetAgentsByAgency 根据代理机构获取代理人列表
func (dao *AgentDAO) GetAgentsByAgency(agencyName string) ([]*model.PatentAgent, error) {
	var agents []*model.PatentAgent
	err := dao.db.Where("agency_name = ?", agencyName).Find(&agents).Error
	if err != nil {
		return nil, err
	}
	return agents, nil
}

// GetAgentStats 获取代理人统计信息
func (dao *AgentDAO) GetAgentStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 总代理人数
	var totalCount int64
	err := dao.db.Model(&model.PatentAgent{}).Count(&totalCount).Error
	if err != nil {
		return nil, fmt.Errorf("获取总代理人数失败: %v", err)
	}
	stats["total_count"] = totalCount

	// 按代理机构统计
	var agencyStats []struct {
		AgencyName string `json:"agency_name"`
		Count      int64  `json:"count"`
	}
	err = dao.db.Model(&model.PatentAgent{}).
		Select("agency_name, COUNT(*) as count").
		Group("agency_name").
		Find(&agencyStats).Error
	if err != nil {
		return nil, fmt.Errorf("获取代理机构统计失败: %v", err)
	}
	stats["agency_stats"] = agencyStats

	return stats, nil
}
