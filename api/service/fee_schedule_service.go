package service

import (
	"fmt"
	"patent-api/api/dao"
	"patent-api/internal/model"
	"strings"
	"time"
)

// CreateFeeScheduleRequest 创建费用缴费计划请求
type CreateFeeScheduleRequest struct {
	Shenqingbh         string `json:"shenqingbh" binding:"required"`
	PatentType         string `json:"patent_type" binding:"required"`
	ApplicationDate    string `json:"application_date" binding:"required"`
	GrantDate          string `json:"grant_date"`
	FirstAnnualFeeYear int    `json:"first_annual_fee_year" binding:"required"`
	LastFeeYear        int    `json:"last_fee_year"`
	ExpiryDate         string `json:"expiry_date" binding:"required"`
	IsActive           bool   `json:"is_active"`
}

// UpdateFeeScheduleRequest 更新费用缴费计划请求
type UpdateFeeScheduleRequest struct {
	ID                 uint   `json:"id" binding:"required"`
	Shenqingbh         string `json:"shenqingbh"`
	PatentType         string `json:"patent_type"`
	ApplicationDate    string `json:"application_date"`
	GrantDate          string `json:"grant_date"`
	FirstAnnualFeeYear int    `json:"first_annual_fee_year"`
	LastFeeYear        int    `json:"last_fee_year"`
	ExpiryDate         string `json:"expiry_date"`
	IsActive           *bool  `json:"is_active"`
}

// FeeScheduleListRequest 费用缴费计划列表请求
type FeeScheduleListRequest struct {
	Page       int    `json:"page" form:"page"`
	PageSize   int    `json:"page_size" form:"page_size"`
	Search     string `json:"search" form:"search"`
	Shenqingbh string `json:"shenqingbh" form:"shenqingbh"`
	PatentType string `json:"patent_type" form:"patent_type"`
	IsActive   *bool  `json:"is_active" form:"is_active"`
}

// FeeScheduleListResponse 费用缴费计划列表响应
type FeeScheduleListResponse struct {
	List       []model.PatentFeeSchedule `json:"list"`
	Total      int64                     `json:"total"`
	Page       int                       `json:"page"`
	PageSize   int                       `json:"page_size"`
	TotalPages int                       `json:"total_pages"`
}

// FeeScheduleService 费用缴费计划服务
type FeeScheduleService struct {
	dao *dao.FeeScheduleDAO
}

// NewFeeScheduleService 创建费用缴费计划服务
func NewFeeScheduleService() *FeeScheduleService {
	return &FeeScheduleService{
		dao: dao.NewFeeScheduleDAO(),
	}
}

// CreateFeeSchedule 创建费用缴费计划
func (s *FeeScheduleService) CreateFeeSchedule(req *CreateFeeScheduleRequest) (*model.PatentFeeSchedule, error) {
	// 验证必要字段
	if err := s.validateCreateRequest(req); err != nil {
		return nil, err
	}

	// 检查申请号是否已存在
	existingSchedule, err := s.dao.GetFeeScheduleByShenqingbh(req.Shenqingbh)
	if err == nil && existingSchedule != nil {
		return nil, fmt.Errorf("申请号已存在费用缴费计划")
	}

	// 解析日期
	applicationDate, err := time.Parse("2006-01-02", req.ApplicationDate)
	if err != nil {
		return nil, fmt.Errorf("申请日期格式错误: %v", err)
	}

	expiryDate, err := time.Parse("2006-01-02", req.ExpiryDate)
	if err != nil {
		return nil, fmt.Errorf("到期日期格式错误: %v", err)
	}

	// 创建费用缴费计划
	schedule := &model.PatentFeeSchedule{
		SHENQINGBH:         req.Shenqingbh,
		PatentType:         model.PatentType(req.PatentType),
		ApplicationDate:    applicationDate,
		FirstAnnualFeeYear: req.FirstAnnualFeeYear,
		LastFeeYear:        req.LastFeeYear,
		ExpiryDate:         expiryDate,
		IsActive:           req.IsActive,
	}

	// 解析授权日期
	if req.GrantDate != "" {
		grantDate, err := time.Parse("2006-01-02", req.GrantDate)
		if err != nil {
			return nil, fmt.Errorf("授权日期格式错误: %v", err)
		}
		schedule.GrantDate = &grantDate
	}

	err = s.dao.CreateFeeSchedule(schedule)
	if err != nil {
		return nil, err
	}
	return schedule, nil
}

// GetFeeScheduleByID 根据ID获取费用缴费计划
func (s *FeeScheduleService) GetFeeScheduleByID(id uint) (*model.PatentFeeSchedule, error) {
	if id == 0 {
		return nil, fmt.Errorf("费用缴费计划ID不能为空")
	}
	return s.dao.GetFeeScheduleByID(id)
}

// GetFeeScheduleList 获取费用缴费计划列表
func (s *FeeScheduleService) GetFeeScheduleList(req *FeeScheduleListRequest) (*FeeScheduleListResponse, error) {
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
	list, total, err := s.dao.GetFeeScheduleList(req.Page, req.PageSize, req.Search, req.Shenqingbh, req.PatentType, req.IsActive)
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	// 转换指针切片为值切片
	resultList := make([]model.PatentFeeSchedule, len(list))
	for i, schedule := range list {
		resultList[i] = *schedule
	}

	return &FeeScheduleListResponse{
		List:       resultList,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// UpdateFeeSchedule 更新费用缴费计划
func (s *FeeScheduleService) UpdateFeeSchedule(req *UpdateFeeScheduleRequest) (*model.PatentFeeSchedule, error) {
	// 验证ID
	if req.ID == 0 {
		return nil, fmt.Errorf("费用缴费计划ID不能为空")
	}

	// 获取现有记录
	existingSchedule, err := s.dao.GetFeeScheduleByID(req.ID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Shenqingbh != "" {
		// 检查申请号是否已被其他记录使用
		if req.Shenqingbh != existingSchedule.SHENQINGBH {
			otherSchedule, err := s.dao.GetFeeScheduleByShenqingbh(req.Shenqingbh)
			if err == nil && otherSchedule != nil && otherSchedule.ID != req.ID {
				return nil, fmt.Errorf("申请号已存在")
			}
		}
		existingSchedule.SHENQINGBH = req.Shenqingbh
	}
	if req.PatentType != "" {
		existingSchedule.PatentType = model.PatentType(req.PatentType)
	}
	if req.FirstAnnualFeeYear > 0 {
		existingSchedule.FirstAnnualFeeYear = req.FirstAnnualFeeYear
	}
	if req.LastFeeYear > 0 {
		existingSchedule.LastFeeYear = req.LastFeeYear
	}
	if req.IsActive != nil {
		existingSchedule.IsActive = *req.IsActive
	}

	// 处理日期字段
	if req.ApplicationDate != "" {
		applicationDate, err := time.Parse("2006-01-02", req.ApplicationDate)
		if err != nil {
			return nil, fmt.Errorf("申请日期格式错误: %v", err)
		}
		existingSchedule.ApplicationDate = applicationDate
	}

	if req.GrantDate != "" {
		grantDate, err := time.Parse("2006-01-02", req.GrantDate)
		if err != nil {
			return nil, fmt.Errorf("授权日期格式错误: %v", err)
		}
		existingSchedule.GrantDate = &grantDate
	}

	if req.ExpiryDate != "" {
		expiryDate, err := time.Parse("2006-01-02", req.ExpiryDate)
		if err != nil {
			return nil, fmt.Errorf("到期日期格式错误: %v", err)
		}
		existingSchedule.ExpiryDate = expiryDate
	}

	err = s.dao.UpdateFeeSchedule(existingSchedule)
	if err != nil {
		return nil, err
	}
	return existingSchedule, nil
}

// DeleteFeeSchedule 删除费用缴费计划
func (s *FeeScheduleService) DeleteFeeSchedule(id uint) error {
	if id == 0 {
		return fmt.Errorf("费用缴费计划ID不能为空")
	}

	// 检查计划是否存在
	_, err := s.dao.GetFeeScheduleByID(id)
	if err != nil {
		return err
	}

	return s.dao.DeleteFeeSchedule(id)
}

// GetFeeSchedulesByShenqingbh 根据申请号获取费用缴费计划
func (s *FeeScheduleService) GetFeeScheduleByShenqingbh(shenqingbh string) (*model.PatentFeeSchedule, error) {
	if shenqingbh == "" {
		return nil, fmt.Errorf("申请号不能为空")
	}
	return s.dao.GetFeeScheduleByShenqingbh(shenqingbh)
}

// GetFeeSchedulesByPatentType 根据专利类型获取费用缴费计划
func (s *FeeScheduleService) GetFeeSchedulesByPatentType(patentType string) ([]model.PatentFeeSchedule, error) {
	if patentType == "" {
		return nil, fmt.Errorf("专利类型不能为空")
	}

	list, err := s.dao.GetFeeSchedulesByPatentType(patentType)
	if err != nil {
		return nil, err
	}

	// 转换指针切片为值切片
	result := make([]model.PatentFeeSchedule, len(list))
	for i, schedule := range list {
		result[i] = *schedule
	}
	return result, nil
}

// GetActiveFeeSchedules 获取有效的费用缴费计划
func (s *FeeScheduleService) GetActiveFeeSchedules() ([]model.PatentFeeSchedule, error) {
	list, err := s.dao.GetActiveFeeSchedules()
	if err != nil {
		return nil, err
	}

	// 转换指针切片为值切片
	result := make([]model.PatentFeeSchedule, len(list))
	for i, schedule := range list {
		result[i] = *schedule
	}
	return result, nil
}

// GetExpiringFeeSchedules 获取即将到期的费用缴费计划
func (s *FeeScheduleService) GetExpiringFeeSchedules(days int) ([]model.PatentFeeSchedule, error) {
	if days <= 0 {
		days = 30 // 默认30天
	}

	list, err := s.dao.GetExpiringFeeSchedules(days)
	if err != nil {
		return nil, err
	}

	// 转换指针切片为值切片
	result := make([]model.PatentFeeSchedule, len(list))
	for i, schedule := range list {
		result[i] = *schedule
	}
	return result, nil
}

// GetFeeScheduleStats 获取费用缴费计划统计
func (s *FeeScheduleService) GetFeeScheduleStats() (map[string]interface{}, error) {
	return s.dao.GetFeeScheduleStats()
}

// validateCreateRequest 验证创建请求
func (s *FeeScheduleService) validateCreateRequest(req *CreateFeeScheduleRequest) error {
	if req.Shenqingbh == "" {
		return fmt.Errorf("申请号不能为空")
	}
	if req.PatentType == "" {
		return fmt.Errorf("专利类型不能为空")
	}
	if req.ApplicationDate == "" {
		return fmt.Errorf("申请日期不能为空")
	}
	if req.FirstAnnualFeeYear <= 0 {
		return fmt.Errorf("首次年费年度必须大于0")
	}
	if req.ExpiryDate == "" {
		return fmt.Errorf("到期日期不能为空")
	}

	// 验证专利类型
	validPatentTypes := []string{"发明专利", "实用新型专利", "外观设计专利"}
	if !stringInSlice(req.PatentType, validPatentTypes) {
		return fmt.Errorf("专利类型无效，必须是：%s", strings.Join(validPatentTypes, "、"))
	}

	return nil
}
