package service

import (
	"fmt"
	"patent-api/api/dao"
	"patent-api/internal/model"
	"strings"
)

// CustomerService 客户服务
type CustomerService struct {
	customerDAO *dao.CustomerDAO
}

// NewCustomerService 创建客户服务实例
func NewCustomerService() *CustomerService {
	return &CustomerService{
		customerDAO: dao.NewCustomerDAO(),
	}
}

// CreateCustomerRequest 创建客户请求
type CreateCustomerRequest struct {
	CustomerName string `json:"customer_name" binding:"required"`
	CustomerType string `json:"customer_type" binding:"required"`
	ContactInfo  string `json:"contact_info"`
}

// UpdateCustomerRequest 更新客户请求
type UpdateCustomerRequest struct {
	ID           uint   `json:"id" binding:"required"`
	CustomerName string `json:"customer_name" binding:"required"`
	CustomerType string `json:"customer_type" binding:"required"`
	ContactInfo  string `json:"contact_info"`
}

// CustomerListRequest 客户列表请求
type CustomerListRequest struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"page_size" form:"page_size"`
	Search   string `json:"search" form:"search"`
}

// CustomerListResponse 客户列表响应
type CustomerListResponse struct {
	List     []*model.PatentCustomer `json:"list"`
	Total    int64                   `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
}

// CreateCustomer 创建客户
func (s *CustomerService) CreateCustomer(req *CreateCustomerRequest) (*model.PatentCustomer, error) {
	// 验证客户名称不能为空
	if strings.TrimSpace(req.CustomerName) == "" {
		return nil, fmt.Errorf("客户名称不能为空")
	}

	// 验证客户类型
	validTypes := []string{"个人", "企业", "机构", "其他"}
	if !contains(validTypes, req.CustomerType) {
		return nil, fmt.Errorf("无效的客户类型，支持的类型：%v", validTypes)
	}

	// 检查客户名称是否已存在
	existingCustomer, err := s.customerDAO.GetCustomerByName(req.CustomerName)
	if err == nil && existingCustomer != nil {
		return nil, fmt.Errorf("客户名称 '%s' 已存在", req.CustomerName)
	}

	// 创建客户实体
	customer := &model.PatentCustomer{
		CustomerName: strings.TrimSpace(req.CustomerName),
		CustomerType: req.CustomerType,
		ContactInfo:  req.ContactInfo,
	}

	// 保存到数据库
	err = s.customerDAO.CreateCustomer(customer)
	if err != nil {
		return nil, fmt.Errorf("创建客户失败: %v", err)
	}

	return customer, nil
}

// GetCustomerByID 根据ID获取客户
func (s *CustomerService) GetCustomerByID(id uint) (*model.PatentCustomer, error) {
	if id == 0 {
		return nil, fmt.Errorf("客户ID不能为空")
	}

	customer, err := s.customerDAO.GetCustomerByID(id)
	if err != nil {
		return nil, fmt.Errorf("获取客户失败: %v", err)
	}

	return customer, nil
}

// GetCustomerList 获取客户列表
func (s *CustomerService) GetCustomerList(req *CustomerListRequest) (*CustomerListResponse, error) {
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
	customers, total, err := s.customerDAO.GetCustomerList(req.Page, req.PageSize, req.Search)
	if err != nil {
		return nil, fmt.Errorf("获取客户列表失败: %v", err)
	}

	return &CustomerListResponse{
		List:     customers,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// UpdateCustomer 更新客户
func (s *CustomerService) UpdateCustomer(req *UpdateCustomerRequest) (*model.PatentCustomer, error) {
	// 验证ID
	if req.ID == 0 {
		return nil, fmt.Errorf("客户ID不能为空")
	}

	// 验证客户名称
	if strings.TrimSpace(req.CustomerName) == "" {
		return nil, fmt.Errorf("客户名称不能为空")
	}

	// 验证客户类型
	validTypes := []string{"个人", "企业", "机构", "其他"}
	if !contains(validTypes, req.CustomerType) {
		return nil, fmt.Errorf("无效的客户类型，支持的类型：%v", validTypes)
	}

	// 获取现有客户
	customer, err := s.customerDAO.GetCustomerByID(req.ID)
	if err != nil {
		return nil, fmt.Errorf("客户不存在: %v", err)
	}

	// 检查名称是否与其他客户重复
	if customer.CustomerName != req.CustomerName {
		existingCustomer, err := s.customerDAO.GetCustomerByName(req.CustomerName)
		if err == nil && existingCustomer != nil && existingCustomer.ID != req.ID {
			return nil, fmt.Errorf("客户名称 '%s' 已被其他客户使用", req.CustomerName)
		}
	}

	// 更新字段
	customer.CustomerName = strings.TrimSpace(req.CustomerName)
	customer.CustomerType = req.CustomerType
	customer.ContactInfo = req.ContactInfo

	// 保存更新
	err = s.customerDAO.UpdateCustomer(customer)
	if err != nil {
		return nil, fmt.Errorf("更新客户失败: %v", err)
	}

	return customer, nil
}

// DeleteCustomer 删除客户
func (s *CustomerService) DeleteCustomer(id uint) error {
	if id == 0 {
		return fmt.Errorf("客户ID不能为空")
	}

	// 检查客户是否存在
	_, err := s.customerDAO.GetCustomerByID(id)
	if err != nil {
		return fmt.Errorf("客户不存在: %v", err)
	}

	// 执行删除
	err = s.customerDAO.DeleteCustomer(id)
	if err != nil {
		return fmt.Errorf("删除客户失败: %v", err)
	}

	return nil
}

// GetCustomerStats 获取客户统计信息
func (s *CustomerService) GetCustomerStats() (map[string]interface{}, error) {
	stats, err := s.customerDAO.GetCustomerStats()
	if err != nil {
		return nil, fmt.Errorf("获取客户统计信息失败: %v", err)
	}
	return stats, nil
}

// GetCustomersByType 根据类型获取客户列表
func (s *CustomerService) GetCustomersByType(customerType string) ([]*model.PatentCustomer, error) {
	if customerType == "" {
		return nil, fmt.Errorf("客户类型不能为空")
	}

	customers, err := s.customerDAO.GetCustomersByType(customerType)
	if err != nil {
		return nil, fmt.Errorf("获取客户列表失败: %v", err)
	}

	return customers, nil
}

// 辅助函数：检查字符串是否在切片中
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
