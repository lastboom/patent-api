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
	stats, err := s.dao.GetFeeScheduleStats()
	if err != nil {
		return nil, err
	}

	// 确保返回前端需要的字段名
	return map[string]interface{}{
		"totalSchedules":     stats["totalSchedules"],
		"activeSchedules":    stats["activeSchedules"],
		"pendingSchedules":   stats["pendingSchedules"],
		"upcomingSchedules":  stats["upcomingSchedules"],
		"completedSchedules": stats["completedSchedules"],
		"totalFeeAmount":     stats["totalFeeAmount"],
		"paidFeeAmount":      stats["paidFeeAmount"],
		"unpaidFeeAmount":    stats["unpaidFeeAmount"],
	}, nil
}

// ConsolidatePatentFees 专利费用规整 - 将专利全部规整到一起
func (s *FeeScheduleService) ConsolidatePatentFees() error {
	// 获取所有有效的费用计划
	schedules, err := s.dao.GetActiveFeeSchedules()
	if err != nil {
		return fmt.Errorf("获取费用计划失败: %v", err)
	}

	for _, schedule := range schedules {
		// 计算首年度缴费截止日期
		firstFeeDueDate := s.calculateFirstFeeDueDate(schedule.ApplicationDate, schedule.FirstAnnualFeeYear)

		// 计算最后年度缴费截止日期
		lastFeeDueDate := s.calculateLastFeeDueDate(schedule.ApplicationDate, schedule.LastFeeYear)

		// 计算下次缴费信息
		nextFeeInfo := s.calculateNextFeeInfo(schedule.ApplicationDate, schedule.FirstAnnualFeeYear, schedule.LastFeeYear)

		// 计算总费用金额
		totalFeeAmount := s.calculateTotalFeeAmount(schedule.PatentType, schedule.FirstAnnualFeeYear, schedule.LastFeeYear)

		// 更新费用计划
		schedule.FirstFeeDueDate = firstFeeDueDate
		schedule.LastFeeDueDate = lastFeeDueDate
		schedule.NextFeeDueDate = nextFeeInfo.DueDate
		schedule.NextFeeYear = nextFeeInfo.Year
		schedule.NextFeeAmount = nextFeeInfo.Amount
		schedule.TotalFeeAmount = totalFeeAmount
		schedule.PaymentStatus = s.determinePaymentStatus(nextFeeInfo.DueDate)

		// 保存到数据库
		if err := s.dao.UpdateFeeSchedule(schedule); err != nil {
			return fmt.Errorf("更新费用计划失败: %v", err)
		}
	}

	return nil
}

// PayFeeImmediately 立即缴费
func (s *FeeScheduleService) PayFeeImmediately(scheduleID uint, paymentAmount float64, paymentDate time.Time) error {
	// 获取费用计划
	schedule, err := s.dao.GetFeeScheduleByID(scheduleID)
	if err != nil {
		return fmt.Errorf("获取费用计划失败: %v", err)
	}

	// 验证缴费金额
	if paymentAmount <= 0 {
		return fmt.Errorf("缴费金额必须大于0")
	}

	// 更新已缴费金额
	schedule.PaidFeeAmount += paymentAmount

	// 检查是否完成当前年度缴费
	if schedule.PaidFeeAmount >= schedule.NextFeeAmount {
		// 计算下一年度的缴费信息
		nextFeeInfo := s.calculateNextFeeInfo(schedule.ApplicationDate, schedule.NextFeeYear+1, schedule.LastFeeYear)
		schedule.NextFeeDueDate = nextFeeInfo.DueDate
		schedule.NextFeeYear = nextFeeInfo.Year
		schedule.NextFeeAmount = nextFeeInfo.Amount
		schedule.PaidFeeAmount = 0 // 重置已缴费金额
	}

	// 更新缴费状态
	schedule.PaymentStatus = s.determinePaymentStatus(schedule.NextFeeDueDate)

	// 保存到数据库
	if err := s.dao.UpdateFeeSchedule(schedule); err != nil {
		return fmt.Errorf("更新费用计划失败: %v", err)
	}

	// 创建缴费记录
	feeRecord := &model.PatentFeeRecord{
		SHENQINGBH:  schedule.SHENQINGBH,
		PatentType:  string(schedule.PatentType),
		FeeType:     "年费",
		FeeYear:     schedule.NextFeeYear,
		FeeAmount:   paymentAmount,
		TotalAmount: paymentAmount,
		DueDate:     schedule.NextFeeDueDate,
		PaymentDate: &paymentDate,
		FeeStatus:   "paid",
		Notes:       "立即缴费",
	}

	// 保存缴费记录
	feeRecordDAO := dao.NewFeeRecordDAO()
	if err := feeRecordDAO.CreateFeeRecord(feeRecord); err != nil {
		return fmt.Errorf("创建缴费记录失败: %v", err)
	}

	return nil
}

// GetConsolidatedFeeSchedules 获取规整后的费用计划列表
func (s *FeeScheduleService) GetConsolidatedFeeSchedules(req *FeeScheduleListRequest) (*FeeScheduleListResponse, error) {
	// 先执行规整
	if err := s.ConsolidatePatentFees(); err != nil {
		return nil, err
	}

	// 获取规整后的列表
	return s.GetFeeScheduleList(req)
}

// calculateFirstFeeDueDate 计算首年度缴费截止日期
func (s *FeeScheduleService) calculateFirstFeeDueDate(applicationDate time.Time, firstYear int) time.Time {
	// 首年度缴费截止日期 = 申请日 + (首年度-1) 年
	return applicationDate.AddDate(firstYear-1, 0, 0)
}

// calculateLastFeeDueDate 计算最后年度缴费截止日期
func (s *FeeScheduleService) calculateLastFeeDueDate(applicationDate time.Time, lastYear int) time.Time {
	// 最后年度缴费截止日期 = 申请日 + (最后年度-1) 年
	return applicationDate.AddDate(lastYear-1, 0, 0)
}

// NextFeeInfo 下次缴费信息
type NextFeeInfo struct {
	Year    int       `json:"year"`
	Amount  float64   `json:"amount"`
	DueDate time.Time `json:"due_date"`
}

// calculateNextFeeInfo 计算下次缴费信息
func (s *FeeScheduleService) calculateNextFeeInfo(applicationDate time.Time, firstYear, lastYear int) NextFeeInfo {
	now := time.Now()
	currentYear := now.Year()

	// 计算当前应该缴费的年度
	applicationYear := applicationDate.Year()
	shouldPayYear := currentYear - applicationYear + 1

	// 确保在有效范围内
	if shouldPayYear < firstYear {
		shouldPayYear = firstYear
	} else if shouldPayYear > lastYear {
		shouldPayYear = lastYear
	}

	// 计算缴费截止日期
	dueDate := applicationDate.AddDate(shouldPayYear-1, 0, 0)

	// 计算缴费金额（简化计算）
	amount := s.getFeeAmountByYear(shouldPayYear)

	return NextFeeInfo{
		Year:    shouldPayYear,
		Amount:  amount,
		DueDate: dueDate,
	}
}

// calculateTotalFeeAmount 计算总费用金额
func (s *FeeScheduleService) calculateTotalFeeAmount(patentType model.PatentType, firstYear, lastYear int) float64 {
	total := 0.0
	for year := firstYear; year <= lastYear; year++ {
		total += s.getFeeAmountByYear(year)
	}
	return total
}

// getFeeAmountByYear 根据年度获取费用金额（简化版本）
func (s *FeeScheduleService) getFeeAmountByYear(year int) float64 {
	// 简化的费用计算，实际应该根据专利类型和年度计算
	switch {
	case year >= 1 && year <= 3:
		return 900.0
	case year >= 4 && year <= 6:
		return 1200.0
	case year >= 7 && year <= 9:
		return 2000.0
	case year >= 10 && year <= 12:
		return 4000.0
	case year >= 13 && year <= 15:
		return 6000.0
	case year >= 16 && year <= 20:
		return 8000.0
	default:
		return 900.0
	}
}

// determinePaymentStatus 确定缴费状态
func (s *FeeScheduleService) determinePaymentStatus(dueDate time.Time) string {
	now := time.Now()

	if now.Before(dueDate) {
		return "pending" // 待缴费
	} else if now.Before(dueDate.AddDate(0, 6, 0)) {
		return "grace_period" // 宽展期
	} else if now.Before(dueDate.AddDate(0, 8, 0)) {
		return "restore_period" // 恢复期
	} else {
		return "expired" // 已失效
	}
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
