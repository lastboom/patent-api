package service

import (
	"fmt"
	"patent-api/api/dao"
	"patent-api/internal/model"
	"strings"
)

// CreateFeeCalculationRuleRequest 创建费用计算规则请求
type CreateFeeCalculationRuleRequest struct {
	RuleName    string  `json:"rule_name" binding:"required"`
	PatentType  string  `json:"patent_type" binding:"required"`
	FeeType     string  `json:"fee_type" binding:"required"`
	StartYear   int     `json:"start_year" binding:"required"`
	EndYear     int     `json:"end_year" binding:"required"`
	FeeAmount   float64 `json:"fee_amount" binding:"required"`
	Description string  `json:"description"`
	IsActive    bool    `json:"is_active"`
}

// UpdateFeeCalculationRuleRequest 更新费用计算规则请求
type UpdateFeeCalculationRuleRequest struct {
	ID          uint    `json:"id" binding:"required"`
	RuleName    string  `json:"rule_name"`
	PatentType  string  `json:"patent_type"`
	FeeType     string  `json:"fee_type"`
	StartYear   int     `json:"start_year"`
	EndYear     int     `json:"end_year"`
	FeeAmount   float64 `json:"fee_amount"`
	Description string  `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

// FeeCalculationRuleListRequest 费用计算规则列表请求
type FeeCalculationRuleListRequest struct {
	Page       int    `json:"page" form:"page"`
	PageSize   int    `json:"page_size" form:"page_size"`
	Search     string `json:"search" form:"search"`
	PatentType string `json:"patent_type" form:"patent_type"`
	FeeType    string `json:"fee_type" form:"fee_type"`
}

// FeeCalculationRuleListResponse 费用计算规则列表响应
type FeeCalculationRuleListResponse struct {
	List       []model.FeeCalculationRule `json:"list"`
	Total      int64                      `json:"total"`
	Page       int                        `json:"page"`
	PageSize   int                        `json:"page_size"`
	TotalPages int                        `json:"total_pages"`
}

// FeeCalculationRuleService 费用计算规则服务
type FeeCalculationRuleService struct {
	dao *dao.FeeCalculationRuleDAO
}

// NewFeeCalculationRuleService 创建费用计算规则服务
func NewFeeCalculationRuleService() *FeeCalculationRuleService {
	return &FeeCalculationRuleService{
		dao: dao.NewFeeCalculationRuleDAO(),
	}
}

// CreateFeeCalculationRule 创建费用计算规则
func (s *FeeCalculationRuleService) CreateFeeCalculationRule(req *CreateFeeCalculationRuleRequest) (*model.FeeCalculationRule, error) {
	// 验证必要字段
	if err := s.validateCreateRequest(req); err != nil {
		return nil, err
	}

	// 检查规则名称是否已存在
	existingRule, err := s.dao.GetFeeCalculationRuleByName(req.RuleName)
	if err == nil && existingRule != nil {
		return nil, fmt.Errorf("规则名称已存在")
	}

	// 创建费用计算规则
	rule := &model.FeeCalculationRule{
		RuleName:    req.RuleName,
		PatentType:  req.PatentType,
		FeeType:     req.FeeType,
		StartYear:   req.StartYear,
		EndYear:     req.EndYear,
		FeeAmount:   req.FeeAmount,
		Description: req.Description,
		IsActive:    req.IsActive,
	}

	err = s.dao.CreateFeeCalculationRule(rule)
	if err != nil {
		return nil, err
	}
	return rule, nil
}

// GetFeeCalculationRuleByID 根据ID获取费用计算规则
func (s *FeeCalculationRuleService) GetFeeCalculationRuleByID(id uint) (*model.FeeCalculationRule, error) {
	if id == 0 {
		return nil, fmt.Errorf("费用计算规则ID不能为空")
	}
	return s.dao.GetFeeCalculationRuleByID(id)
}

// GetFeeCalculationRuleList 获取费用计算规则列表
func (s *FeeCalculationRuleService) GetFeeCalculationRuleList(req *FeeCalculationRuleListRequest) (*FeeCalculationRuleListResponse, error) {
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

	// 查询数据
	list, total, err := s.dao.GetFeeCalculationRuleList(req.Page, req.PageSize, req.Search, req.PatentType, req.FeeType)
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	// 转换指针切片为值切片
	resultList := make([]model.FeeCalculationRule, len(list))
	for i, rule := range list {
		resultList[i] = *rule
	}

	return &FeeCalculationRuleListResponse{
		List:       resultList,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// UpdateFeeCalculationRule 更新费用计算规则
func (s *FeeCalculationRuleService) UpdateFeeCalculationRule(req *UpdateFeeCalculationRuleRequest) (*model.FeeCalculationRule, error) {
	// 验证ID
	if req.ID == 0 {
		return nil, fmt.Errorf("费用计算规则ID不能为空")
	}

	// 获取现有记录
	existingRule, err := s.dao.GetFeeCalculationRuleByID(req.ID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.RuleName != "" {
		// 检查规则名称是否已被其他记录使用
		if req.RuleName != existingRule.RuleName {
			otherRule, err := s.dao.GetFeeCalculationRuleByName(req.RuleName)
			if err == nil && otherRule != nil && otherRule.ID != req.ID {
				return nil, fmt.Errorf("规则名称已存在")
			}
		}
		existingRule.RuleName = req.RuleName
	}
	if req.PatentType != "" {
		existingRule.PatentType = req.PatentType
	}
	if req.FeeType != "" {
		existingRule.FeeType = req.FeeType
	}
	if req.StartYear > 0 {
		existingRule.StartYear = req.StartYear
	}
	if req.EndYear > 0 {
		existingRule.EndYear = req.EndYear
	}
	if req.FeeAmount > 0 {
		existingRule.FeeAmount = req.FeeAmount
	}
	if req.Description != "" {
		existingRule.Description = req.Description
	}
	if req.IsActive != nil {
		existingRule.IsActive = *req.IsActive
	}

	err = s.dao.UpdateFeeCalculationRule(existingRule)
	if err != nil {
		return nil, err
	}
	return existingRule, nil
}

// DeleteFeeCalculationRule 删除费用计算规则
func (s *FeeCalculationRuleService) DeleteFeeCalculationRule(id uint) error {
	if id == 0 {
		return fmt.Errorf("费用计算规则ID不能为空")
	}

	// 检查规则是否存在
	_, err := s.dao.GetFeeCalculationRuleByID(id)
	if err != nil {
		return err
	}

	return s.dao.DeleteFeeCalculationRule(id)
}

// GetFeeCalculationRulesByPatentType 根据专利类型获取费用计算规则
func (s *FeeCalculationRuleService) GetFeeCalculationRulesByPatentType(patentType string) ([]model.FeeCalculationRule, error) {
	if patentType == "" {
		return nil, fmt.Errorf("专利类型不能为空")
	}

	list, err := s.dao.GetFeeCalculationRulesByPatentType(patentType)
	if err != nil {
		return nil, err
	}

	// 转换指针切片为值切片
	result := make([]model.FeeCalculationRule, len(list))
	for i, rule := range list {
		result[i] = *rule
	}
	return result, nil
}

// GetFeeCalculationRulesByFeeType 根据费用类型获取费用计算规则
func (s *FeeCalculationRuleService) GetFeeCalculationRulesByFeeType(feeType string) ([]model.FeeCalculationRule, error) {
	if feeType == "" {
		return nil, fmt.Errorf("费用类型不能为空")
	}

	list, err := s.dao.GetFeeCalculationRulesByFeeType(feeType)
	if err != nil {
		return nil, err
	}

	// 转换指针切片为值切片
	result := make([]model.FeeCalculationRule, len(list))
	for i, rule := range list {
		result[i] = *rule
	}
	return result, nil
}

// GetActiveFeeCalculationRules 获取有效的费用计算规则
func (s *FeeCalculationRuleService) GetActiveFeeCalculationRules() ([]model.FeeCalculationRule, error) {
	list, err := s.dao.GetActiveFeeCalculationRules()
	if err != nil {
		return nil, err
	}

	// 转换指针切片为值切片
	result := make([]model.FeeCalculationRule, len(list))
	for i, rule := range list {
		result[i] = *rule
	}
	return result, nil
}

// GetFeeCalculationRuleStats 获取费用计算规则统计
func (s *FeeCalculationRuleService) GetFeeCalculationRuleStats() (map[string]interface{}, error) {
	return s.dao.GetFeeCalculationRuleStats()
}

// validateCreateRequest 验证创建请求
func (s *FeeCalculationRuleService) validateCreateRequest(req *CreateFeeCalculationRuleRequest) error {
	if req.RuleName == "" {
		return fmt.Errorf("规则名称不能为空")
	}
	if req.PatentType == "" {
		return fmt.Errorf("专利类型不能为空")
	}
	if req.FeeType == "" {
		return fmt.Errorf("费用类型不能为空")
	}
	if req.StartYear <= 0 {
		return fmt.Errorf("起始年度必须大于0")
	}
	if req.EndYear <= 0 {
		return fmt.Errorf("结束年度必须大于0")
	}
	if req.StartYear > req.EndYear {
		return fmt.Errorf("起始年度不能大于结束年度")
	}
	if req.FeeAmount <= 0 {
		return fmt.Errorf("费用金额必须大于0")
	}

	// 验证专利类型
	validPatentTypes := []string{"发明", "实用新型", "外观设计"}
	if !stringInSlice(req.PatentType, validPatentTypes) {
		return fmt.Errorf("专利类型无效，必须是：%s", strings.Join(validPatentTypes, "、"))
	}

	// 验证费用类型
	validFeeTypes := []string{"申请费", "实质审查费", "年费", "登记费", "公告费", "印刷费", "优先权要求费", "附加费", "延长费", "恢复费", "著录事项变更费", "复审费", "无效宣告费"}
	if !stringInSlice(req.FeeType, validFeeTypes) {
		return fmt.Errorf("费用类型无效")
	}

	return nil
}
