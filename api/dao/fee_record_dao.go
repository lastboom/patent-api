package dao

import (
	"fmt"
	"patent-api/config"
	"patent-api/internal/model"

	"gorm.io/gorm"
)

// FeeRecordDAO 专利费用记录数据访问对象
type FeeRecordDAO struct {
	db *gorm.DB
}

// NewFeeRecordDAO 创建费用记录DAO实例
func NewFeeRecordDAO() *FeeRecordDAO {
	return &FeeRecordDAO{
		db: config.GetDB(),
	}
}

// CreateFeeRecord 创建费用记录
func (dao *FeeRecordDAO) CreateFeeRecord(record *model.PatentFeeRecord) error {
	return dao.db.Create(record).Error
}

// GetFeeRecordByID 根据ID获取费用记录
func (dao *FeeRecordDAO) GetFeeRecordByID(id uint) (*model.PatentFeeRecord, error) {
	var record model.PatentFeeRecord
	err := dao.db.First(&record, id).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// GetFeeRecordList 获取费用记录列表
func (dao *FeeRecordDAO) GetFeeRecordList(page, pageSize int, search, shenqingbh, status string) ([]*model.PatentFeeRecord, int64, error) {
	var records []*model.PatentFeeRecord
	var total int64

	// 构建查询条件
	query := dao.db.Model(&model.PatentFeeRecord{})
	if search != "" {
		query = query.Where("shenqingbh LIKE ? OR patent_type LIKE ? OR fee_type LIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if shenqingbh != "" {
		query = query.Where("shenqingbh = ?", shenqingbh)
	}
	if status != "" {
		query = query.Where("fee_status = ?", status)
	}

	// 获取总数
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Order("due_date ASC").Find(&records).Error
	if err != nil {
		return nil, 0, err
	}

	return records, total, nil
}

// UpdateFeeRecord 更新费用记录
func (dao *FeeRecordDAO) UpdateFeeRecord(record *model.PatentFeeRecord) error {
	return dao.db.Save(record).Error
}

// GetFeeRecordsByShenqingbh 根据申请号获取费用记录
func (dao *FeeRecordDAO) GetFeeRecordsByShenqingbh(shenqingbh string) ([]*model.PatentFeeRecord, error) {
	var records []*model.PatentFeeRecord
	err := dao.db.Where("shenqingbh = ?", shenqingbh).Order("fee_year ASC").Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

// GetOverdueFeeRecords 获取逾期费用记录
func (dao *FeeRecordDAO) GetOverdueFeeRecords() ([]*model.PatentFeeRecord, error) {
	var records []*model.PatentFeeRecord
	err := dao.db.Where("fee_status = 'pending' AND due_date < NOW()").Find(&records).Error
	if err != nil {
		return nil, err
	}
	return records, nil
}

// GetFeeRecordStats 获取费用记录统计信息
func (dao *FeeRecordDAO) GetFeeRecordStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 总记录数
	var totalCount int64
	err := dao.db.Model(&model.PatentFeeRecord{}).Count(&totalCount).Error
	if err != nil {
		return nil, fmt.Errorf("获取总记录数失败: %v", err)
	}
	stats["total_count"] = totalCount

	// 按状态统计
	var statusStats []struct {
		FeeStatus string `json:"fee_status"`
		Count     int64  `json:"count"`
	}
	err = dao.db.Model(&model.PatentFeeRecord{}).
		Select("fee_status, COUNT(*) as count").
		Group("fee_status").
		Find(&statusStats).Error
	if err != nil {
		return nil, fmt.Errorf("获取状态统计失败: %v", err)
	}
	stats["status_stats"] = statusStats

	// 按专利类型统计
	var typeStats []struct {
		PatentType string `json:"patent_type"`
		Count      int64  `json:"count"`
	}
	err = dao.db.Model(&model.PatentFeeRecord{}).
		Select("patent_type, COUNT(*) as count").
		Group("patent_type").
		Find(&typeStats).Error
	if err != nil {
		return nil, fmt.Errorf("获取专利类型统计失败: %v", err)
	}
	stats["type_stats"] = typeStats

	return stats, nil
}
