package dao

import (
	"fmt"
	"patent-api/config"
	"patent-api/internal/model"

	"gorm.io/gorm"
)

// FeeCalculationRuleDAO 费用计算规则数据访问对象
type FeeCalculationRuleDAO struct {
	db *gorm.DB
}

// NewFeeCalculationRuleDAO 创建费用计算规则DAO实例
func NewFeeCalculationRuleDAO() *FeeCalculationRuleDAO {
	return &FeeCalculationRuleDAO{
		db: config.GetDB(),
	}
}

// CreateFeeCalculationRule 创建费用计算规则
func (dao *FeeCalculationRuleDAO) CreateFeeCalculationRule(rule *model.FeeCalculationRule) error {
	return dao.db.Create(rule).Error
}

// GetFeeCalculationRuleByID 根据ID获取费用计算规则
func (dao *FeeCalculationRuleDAO) GetFeeCalculationRuleByID(id uint) (*model.FeeCalculationRule, error) {
	var rule model.FeeCalculationRule
	err := dao.db.First(&rule, id).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

// GetFeeCalculationRuleList 获取费用计算规则列表
func (dao *FeeCalculationRuleDAO) GetFeeCalculationRuleList(page, pageSize int, search, patentType, feeType string) ([]*model.FeeCalculationRule, int64, error) {
	var rules []*model.FeeCalculationRule
	var total int64

	// 构建查询条件
	query := dao.db.Model(&model.FeeCalculationRule{})
	if search != "" {
		query = query.Where("rule_name LIKE ? OR description LIKE ?", "%"+search+"%", "%"+search+"%")
	}
	if patentType != "" {
		query = query.Where("patent_type = ?", patentType)
	}
	if feeType != "" {
		query = query.Where("fee_type = ?", feeType)
	}

	// 获取总数
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&rules).Error
	if err != nil {
		return nil, 0, err
	}

	return rules, total, nil
}

// UpdateFeeCalculationRule 更新费用计算规则
func (dao *FeeCalculationRuleDAO) UpdateFeeCalculationRule(rule *model.FeeCalculationRule) error {
	return dao.db.Save(rule).Error
}

// DeleteFeeCalculationRule 删除费用计算规则
func (dao *FeeCalculationRuleDAO) DeleteFeeCalculationRule(id uint) error {
	return dao.db.Delete(&model.FeeCalculationRule{}, id).Error
}

// GetFeeCalculationRuleByName 根据规则名称获取费用计算规则
func (dao *FeeCalculationRuleDAO) GetFeeCalculationRuleByName(ruleName string) (*model.FeeCalculationRule, error) {
	var rule model.FeeCalculationRule
	err := dao.db.Where("rule_name = ?", ruleName).First(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

// GetFeeCalculationRulesByPatentType 根据专利类型获取费用计算规则
func (dao *FeeCalculationRuleDAO) GetFeeCalculationRulesByPatentType(patentType string) ([]*model.FeeCalculationRule, error) {
	var rules []*model.FeeCalculationRule
	err := dao.db.Where("patent_type = ? AND is_active = ?", patentType, true).Order("fee_type ASC, start_year ASC").Find(&rules).Error
	if err != nil {
		return nil, err
	}
	return rules, nil
}

// GetFeeCalculationRulesByFeeType 根据费用类型获取费用计算规则
func (dao *FeeCalculationRuleDAO) GetFeeCalculationRulesByFeeType(feeType string) ([]*model.FeeCalculationRule, error) {
	var rules []*model.FeeCalculationRule
	err := dao.db.Where("fee_type = ? AND is_active = ?", feeType, true).Order("patent_type ASC, start_year ASC").Find(&rules).Error
	if err != nil {
		return nil, err
	}
	return rules, nil
}

// GetActiveFeeCalculationRules 获取有效的费用计算规则
func (dao *FeeCalculationRuleDAO) GetActiveFeeCalculationRules() ([]*model.FeeCalculationRule, error) {
	var rules []*model.FeeCalculationRule
	err := dao.db.Where("is_active = ?", true).Order("patent_type ASC, fee_type ASC, start_year ASC").Find(&rules).Error
	if err != nil {
		return nil, err
	}
	return rules, nil
}

// GetFeeCalculationRuleStats 获取费用计算规则统计信息
func (dao *FeeCalculationRuleDAO) GetFeeCalculationRuleStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 总规则数
	var totalCount int64
	err := dao.db.Model(&model.FeeCalculationRule{}).Count(&totalCount).Error
	if err != nil {
		return nil, fmt.Errorf("获取总规则数失败: %v", err)
	}
	stats["total_count"] = totalCount

	// 有效规则数
	var activeCount int64
	err = dao.db.Model(&model.FeeCalculationRule{}).Where("is_active = ?", true).Count(&activeCount).Error
	if err != nil {
		return nil, fmt.Errorf("获取有效规则数失败: %v", err)
	}
	stats["active_count"] = activeCount

	// 按专利类型统计
	var patentTypeStats []struct {
		PatentType string `json:"patent_type"`
		Count      int64  `json:"count"`
	}
	err = dao.db.Model(&model.FeeCalculationRule{}).
		Select("patent_type, COUNT(*) as count").
		Group("patent_type").
		Find(&patentTypeStats).Error
	if err != nil {
		return nil, fmt.Errorf("获取专利类型统计失败: %v", err)
	}
	stats["patent_type_stats"] = patentTypeStats

	// 按费用类型统计
	var feeTypeStats []struct {
		FeeType string `json:"fee_type"`
		Count   int64  `json:"count"`
	}
	err = dao.db.Model(&model.FeeCalculationRule{}).
		Select("fee_type, COUNT(*) as count").
		Group("fee_type").
		Find(&feeTypeStats).Error
	if err != nil {
		return nil, fmt.Errorf("获取费用类型统计失败: %v", err)
	}
	stats["fee_type_stats"] = feeTypeStats

	return stats, nil
}
