package service

import (
	"fmt"
	"patent-api/api/dao"
	"patent-api/internal/model"
	"strings"
	"time"
)

// CreateFeeRecordRequest 创建费用记录请求
type CreateFeeRecordRequest struct {
	Shenqingbh       string  `json:"shenqingbh" binding:"required"`
	PatentType       string  `json:"patent_type" binding:"required"`
	FeeType          string  `json:"fee_type" binding:"required"`
	FeeYear          int     `json:"fee_year" binding:"required"`
	FeeAmount        float64 `json:"fee_amount" binding:"required"`
	LateFee          float64 `json:"late_fee"`
	TotalAmount      float64 `json:"total_amount"`
	DueDate          string  `json:"due_date" binding:"required"`
	GracePeriodEnd   string  `json:"grace_period_end"`
	RestorePeriodEnd string  `json:"restore_period_end"`
	FeeStatus        string  `json:"fee_status"`
	PaymentDate      string  `json:"payment_date"`
	Notes            string  `json:"notes"`
}

// UpdateFeeRecordRequest 更新费用记录请求
type UpdateFeeRecordRequest struct {
	ID               uint    `json:"id" binding:"required"`
	Shenqingbh       string  `json:"shenqingbh"`
	PatentType       string  `json:"patent_type"`
	FeeType          string  `json:"fee_type"`
	FeeYear          int     `json:"fee_year"`
	FeeAmount        float64 `json:"fee_amount"`
	LateFee          float64 `json:"late_fee"`
	TotalAmount      float64 `json:"total_amount"`
	DueDate          string  `json:"due_date"`
	GracePeriodEnd   string  `json:"grace_period_end"`
	RestorePeriodEnd string  `json:"restore_period_end"`
	FeeStatus        string  `json:"fee_status"`
	PaymentDate      string  `json:"payment_date"`
	Notes            string  `json:"notes"`
}

// FeeRecordListRequest 费用记录列表请求
type FeeRecordListRequest struct {
	Page       int    `json:"page" form:"page"`
	PageSize   int    `json:"page_size" form:"page_size"`
	Search     string `json:"search" form:"search"`
	Shenqingbh string `json:"shenqingbh" form:"shenqingbh"`
	FeeStatus  string `json:"fee_status" form:"fee_status"`
}

// FeeRecordListResponse 费用记录列表响应
type FeeRecordListResponse struct {
	List       []model.PatentFeeRecord `json:"list"`
	Total      int64                   `json:"total"`
	Page       int                     `json:"page"`
	PageSize   int                     `json:"page_size"`
	TotalPages int                     `json:"total_pages"`
}

// FeeRecordService 费用记录服务
type FeeRecordService struct {
	dao *dao.FeeRecordDAO
}

// NewFeeRecordService 创建费用记录服务
func NewFeeRecordService() *FeeRecordService {
	return &FeeRecordService{
		dao: dao.NewFeeRecordDAO(),
	}
}

// CreateFeeRecord 创建费用记录
func (s *FeeRecordService) CreateFeeRecord(req *CreateFeeRecordRequest) (*model.PatentFeeRecord, error) {
	// 验证必要字段
	if err := s.validateCreateRequest(req); err != nil {
		return nil, err
	}

	// 解析日期
	dueDate, err := time.Parse("2006-01-02", req.DueDate)
	if err != nil {
		return nil, fmt.Errorf("到期日期格式错误: %v", err)
	}

	// 创建费用记录
	feeRecord := &model.PatentFeeRecord{
		SHENQINGBH:  req.Shenqingbh,
		PatentType:  req.PatentType,
		FeeType:     req.FeeType,
		FeeYear:     req.FeeYear,
		FeeAmount:   req.FeeAmount,
		LateFee:     req.LateFee,
		TotalAmount: req.TotalAmount,
		DueDate:     dueDate,
		FeeStatus:   req.FeeStatus,
		Notes:       req.Notes,
	}

	// 如果未提供总金额，则计算总金额
	if feeRecord.TotalAmount == 0 {
		feeRecord.TotalAmount = feeRecord.FeeAmount + feeRecord.LateFee
	}

	// 如果未提供状态，默认为待缴费
	if feeRecord.FeeStatus == "" {
		feeRecord.FeeStatus = "pending"
	}

	// 解析宽限期和恢复期
	if req.GracePeriodEnd != "" {
		gracePeriodEnd, err := time.Parse("2006-01-02", req.GracePeriodEnd)
		if err != nil {
			return nil, fmt.Errorf("宽限期结束日期格式错误: %v", err)
		}
		feeRecord.GracePeriodEnd = gracePeriodEnd
	}

	if req.RestorePeriodEnd != "" {
		restorePeriodEnd, err := time.Parse("2006-01-02", req.RestorePeriodEnd)
		if err != nil {
			return nil, fmt.Errorf("恢复期结束日期格式错误: %v", err)
		}
		feeRecord.RestorePeriodEnd = restorePeriodEnd
	}

	// 解析缴费日期
	if req.PaymentDate != "" {
		paymentDate, err := time.Parse("2006-01-02", req.PaymentDate)
		if err != nil {
			return nil, fmt.Errorf("缴费日期格式错误: %v", err)
		}
		feeRecord.PaymentDate = &paymentDate
	}

	// 计算剩余天数
	feeRecord.RemainingDays = int(time.Until(dueDate).Hours() / 24)

	err = s.dao.CreateFeeRecord(feeRecord)
	if err != nil {
		return nil, err
	}
	return feeRecord, nil
}

// GetFeeRecordByID 根据ID获取费用记录
func (s *FeeRecordService) GetFeeRecordByID(id uint) (*model.PatentFeeRecord, error) {
	if id == 0 {
		return nil, fmt.Errorf("费用记录ID不能为空")
	}
	return s.dao.GetFeeRecordByID(id)
}

// GetFeeRecordList 获取费用记录列表
func (s *FeeRecordService) GetFeeRecordList(req *FeeRecordListRequest) (*FeeRecordListResponse, error) {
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
	list, total, err := s.dao.GetFeeRecordList(req.Page, req.PageSize, req.Search, req.Shenqingbh, req.FeeStatus)
	if err != nil {
		return nil, err
	}

	// 计算总页数
	totalPages := int(total) / req.PageSize
	if int(total)%req.PageSize > 0 {
		totalPages++
	}

	// 转换指针切片为值切片
	resultList := make([]model.PatentFeeRecord, len(list))
	for i, record := range list {
		resultList[i] = *record
	}

	return &FeeRecordListResponse{
		List:       resultList,
		Total:      total,
		Page:       req.Page,
		PageSize:   req.PageSize,
		TotalPages: totalPages,
	}, nil
}

// UpdateFeeRecord 更新费用记录
func (s *FeeRecordService) UpdateFeeRecord(req *UpdateFeeRecordRequest) (*model.PatentFeeRecord, error) {
	// 验证ID
	if req.ID == 0 {
		return nil, fmt.Errorf("费用记录ID不能为空")
	}

	// 获取现有记录
	existingRecord, err := s.dao.GetFeeRecordByID(req.ID)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if req.Shenqingbh != "" {
		existingRecord.SHENQINGBH = req.Shenqingbh
	}
	if req.PatentType != "" {
		existingRecord.PatentType = req.PatentType
	}
	if req.FeeType != "" {
		existingRecord.FeeType = req.FeeType
	}
	if req.FeeYear > 0 {
		existingRecord.FeeYear = req.FeeYear
	}
	if req.FeeAmount > 0 {
		existingRecord.FeeAmount = req.FeeAmount
	}
	if req.LateFee >= 0 {
		existingRecord.LateFee = req.LateFee
	}
	if req.TotalAmount > 0 {
		existingRecord.TotalAmount = req.TotalAmount
	}
	if req.FeeStatus != "" {
		existingRecord.FeeStatus = req.FeeStatus
	}
	if req.Notes != "" {
		existingRecord.Notes = req.Notes
	}

	// 处理日期字段
	if req.DueDate != "" {
		dueDate, err := time.Parse("2006-01-02", req.DueDate)
		if err != nil {
			return nil, fmt.Errorf("到期日期格式错误: %v", err)
		}
		existingRecord.DueDate = dueDate
		existingRecord.RemainingDays = int(time.Until(dueDate).Hours() / 24)
	}

	if req.GracePeriodEnd != "" {
		gracePeriodEnd, err := time.Parse("2006-01-02", req.GracePeriodEnd)
		if err != nil {
			return nil, fmt.Errorf("宽限期结束日期格式错误: %v", err)
		}
		existingRecord.GracePeriodEnd = gracePeriodEnd
	}

	if req.RestorePeriodEnd != "" {
		restorePeriodEnd, err := time.Parse("2006-01-02", req.RestorePeriodEnd)
		if err != nil {
			return nil, fmt.Errorf("恢复期结束日期格式错误: %v", err)
		}
		existingRecord.RestorePeriodEnd = restorePeriodEnd
	}

	if req.PaymentDate != "" {
		paymentDate, err := time.Parse("2006-01-02", req.PaymentDate)
		if err != nil {
			return nil, fmt.Errorf("缴费日期格式错误: %v", err)
		}
		existingRecord.PaymentDate = &paymentDate
	}

	err = s.dao.UpdateFeeRecord(existingRecord)
	if err != nil {
		return nil, err
	}
	return existingRecord, nil
}

// GetFeeRecordsByShenqingbh 根据申请号获取费用记录
func (s *FeeRecordService) GetFeeRecordsByShenqingbh(shenqingbh string) ([]model.PatentFeeRecord, error) {
	if shenqingbh == "" {
		return nil, fmt.Errorf("申请号不能为空")
	}

	list, err := s.dao.GetFeeRecordsByShenqingbh(shenqingbh)
	if err != nil {
		return nil, err
	}

	// 转换指针切片为值切片
	result := make([]model.PatentFeeRecord, len(list))
	for i, record := range list {
		result[i] = *record
	}
	return result, nil
}

// GetOverdueFeeRecords 获取逾期费用记录
func (s *FeeRecordService) GetOverdueFeeRecords() ([]model.PatentFeeRecord, error) {
	list, err := s.dao.GetOverdueFeeRecords()
	if err != nil {
		return nil, err
	}

	// 转换指针切片为值切片
	result := make([]model.PatentFeeRecord, len(list))
	for i, record := range list {
		result[i] = *record
	}
	return result, nil
}

// GetFeeRecordStats 获取费用记录统计
func (s *FeeRecordService) GetFeeRecordStats() (map[string]interface{}, error) {
	return s.dao.GetFeeRecordStats()
}

// validateCreateRequest 验证创建请求
func (s *FeeRecordService) validateCreateRequest(req *CreateFeeRecordRequest) error {
	if req.Shenqingbh == "" {
		return fmt.Errorf("申请号不能为空")
	}
	if req.PatentType == "" {
		return fmt.Errorf("专利类型不能为空")
	}
	if req.FeeType == "" {
		return fmt.Errorf("费用类型不能为空")
	}
	if req.FeeYear <= 0 {
		return fmt.Errorf("费用年度必须大于0")
	}
	if req.FeeAmount <= 0 {
		return fmt.Errorf("费用金额必须大于0")
	}
	if req.DueDate == "" {
		return fmt.Errorf("到期日期不能为空")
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

	// 验证费用状态
	if req.FeeStatus != "" {
		validStatuses := []string{"pending", "paid", "overdue", "exempted"}
		if !stringInSlice(req.FeeStatus, validStatuses) {
			return fmt.Errorf("费用状态无效，必须是：pending、paid、overdue、exempted")
		}
	}

	return nil
}

// stringInSlice 检查字符串是否在切片中
func stringInSlice(str string, slice []string) bool {
	for _, s := range slice {
		if s == str {
			return true
		}
	}
	return false
}
