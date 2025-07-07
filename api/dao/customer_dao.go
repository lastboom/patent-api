package dao

import (
	"fmt"
	"patent-api/config"
	"patent-api/internal/model"

	"gorm.io/gorm"
)

// CustomerDAO 客户信息数据访问对象
type CustomerDAO struct {
	db *gorm.DB
}

// NewCustomerDAO 创建客户DAO实例
func NewCustomerDAO() *CustomerDAO {
	return &CustomerDAO{
		db: config.GetDB(),
	}
}

// CreateCustomer 创建客户
func (dao *CustomerDAO) CreateCustomer(customer *model.PatentCustomer) error {
	return dao.db.Create(customer).Error
}

// GetCustomerByID 根据ID获取客户
func (dao *CustomerDAO) GetCustomerByID(id uint) (*model.PatentCustomer, error) {
	var customer model.PatentCustomer
	err := dao.db.First(&customer, id).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// GetCustomerList 获取客户列表
func (dao *CustomerDAO) GetCustomerList(page, pageSize int, search string) ([]*model.PatentCustomer, int64, error) {
	var customers []*model.PatentCustomer
	var total int64

	// 构建查询条件
	query := dao.db.Model(&model.PatentCustomer{})
	if search != "" {
		query = query.Where("customer_name LIKE ? OR customer_type LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// 获取总数
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&customers).Error
	if err != nil {
		return nil, 0, err
	}

	return customers, total, nil
}

// UpdateCustomer 更新客户信息
func (dao *CustomerDAO) UpdateCustomer(customer *model.PatentCustomer) error {
	return dao.db.Save(customer).Error
}

// DeleteCustomer 删除客户
func (dao *CustomerDAO) DeleteCustomer(id uint) error {
	return dao.db.Delete(&model.PatentCustomer{}, id).Error
}

// GetCustomerByName 根据客户名称获取客户
func (dao *CustomerDAO) GetCustomerByName(customerName string) (*model.PatentCustomer, error) {
	var customer model.PatentCustomer
	err := dao.db.Where("customer_name = ?", customerName).First(&customer).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// GetCustomersByType 根据客户类型获取客户列表
func (dao *CustomerDAO) GetCustomersByType(customerType string) ([]*model.PatentCustomer, error) {
	var customers []*model.PatentCustomer
	err := dao.db.Where("customer_type = ?", customerType).Find(&customers).Error
	if err != nil {
		return nil, err
	}
	return customers, nil
}

// GetCustomerStats 获取客户统计信息
func (dao *CustomerDAO) GetCustomerStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 总客户数
	var totalCount int64
	err := dao.db.Model(&model.PatentCustomer{}).Count(&totalCount).Error
	if err != nil {
		return nil, fmt.Errorf("获取总客户数失败: %v", err)
	}
	stats["total_count"] = totalCount

	// 按类型统计
	var typeStats []struct {
		CustomerType string `json:"customer_type"`
		Count        int64  `json:"count"`
	}
	err = dao.db.Model(&model.PatentCustomer{}).
		Select("customer_type, COUNT(*) as count").
		Group("customer_type").
		Find(&typeStats).Error
	if err != nil {
		return nil, fmt.Errorf("获取客户类型统计失败: %v", err)
	}
	stats["type_stats"] = typeStats

	return stats, nil
}
