package dao

import (
	"patent-api/config"
	"patent-api/internal/model"
	"time"

	"gorm.io/gorm"
)

// FeeScheduleDAO 专利费用缴费计划数据访问对象
type FeeScheduleDAO struct {
	db *gorm.DB
}

// NewFeeScheduleDAO 创建费用缴费计划DAO实例
func NewFeeScheduleDAO() *FeeScheduleDAO {
	return &FeeScheduleDAO{
		db: config.GetDB(),
	}
}

// CreateFeeSchedule 创建费用缴费计划
func (dao *FeeScheduleDAO) CreateFeeSchedule(schedule *model.PatentFeeSchedule) error {
	return dao.db.Create(schedule).Error
}

// GetFeeScheduleByID 根据ID获取费用缴费计划
func (dao *FeeScheduleDAO) GetFeeScheduleByID(id uint) (*model.PatentFeeSchedule, error) {
	var schedule model.PatentFeeSchedule
	err := dao.db.First(&schedule, id).Error
	if err != nil {
		return nil, err
	}
	return &schedule, nil
}

// GetFeeScheduleList 获取费用缴费计划列表
func (dao *FeeScheduleDAO) GetFeeScheduleList(page, pageSize int, search, shenqingbh, patentType string, isActive *bool) ([]*model.PatentFeeSchedule, int64, error) {
	var schedules []*model.PatentFeeSchedule
	var total int64

	// 构建查询条件
	query := dao.db.Model(&model.PatentFeeSchedule{})
	if search != "" {
		query = query.Where("shenqingbh LIKE ?", "%"+search+"%")
	}
	if shenqingbh != "" {
		query = query.Where("shenqingbh = ?", shenqingbh)
	}
	if patentType != "" {
		query = query.Where("patent_type = ?", patentType)
	}
	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}

	// 获取总数
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err = query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&schedules).Error
	if err != nil {
		return nil, 0, err
	}

	return schedules, total, nil
}

// UpdateFeeSchedule 更新费用缴费计划
func (dao *FeeScheduleDAO) UpdateFeeSchedule(schedule *model.PatentFeeSchedule) error {
	return dao.db.Save(schedule).Error
}

// DeleteFeeSchedule 删除费用缴费计划
func (dao *FeeScheduleDAO) DeleteFeeSchedule(id uint) error {
	return dao.db.Delete(&model.PatentFeeSchedule{}, id).Error
}

// GetFeeScheduleByShenqingbh 根据申请号获取费用缴费计划
func (dao *FeeScheduleDAO) GetFeeScheduleByShenqingbh(shenqingbh string) (*model.PatentFeeSchedule, error) {
	var schedule model.PatentFeeSchedule
	err := dao.db.Where("shenqingbh = ?", shenqingbh).First(&schedule).Error
	if err != nil {
		return nil, err
	}
	return &schedule, nil
}

// GetFeeSchedulesByPatentType 根据专利类型获取费用缴费计划
func (dao *FeeScheduleDAO) GetFeeSchedulesByPatentType(patentType string) ([]*model.PatentFeeSchedule, error) {
	var schedules []*model.PatentFeeSchedule
	err := dao.db.Where("patent_type = ? AND is_active = ?", patentType, true).Order("application_date DESC").Find(&schedules).Error
	if err != nil {
		return nil, err
	}
	return schedules, nil
}

// GetActiveFeeSchedules 获取有效的费用缴费计划
func (dao *FeeScheduleDAO) GetActiveFeeSchedules() ([]*model.PatentFeeSchedule, error) {
	var schedules []*model.PatentFeeSchedule
	err := dao.db.Where("is_active = ?", true).Order("application_date DESC").Find(&schedules).Error
	if err != nil {
		return nil, err
	}
	return schedules, nil
}

// GetExpiringFeeSchedules 获取即将到期的费用缴费计划
func (dao *FeeScheduleDAO) GetExpiringFeeSchedules(days int) ([]*model.PatentFeeSchedule, error) {
	var schedules []*model.PatentFeeSchedule
	targetDate := time.Now().AddDate(0, 0, days)
	err := dao.db.Where("is_active = ? AND expiry_date <= ?", true, targetDate).Order("expiry_date ASC").Find(&schedules).Error
	if err != nil {
		return nil, err
	}
	return schedules, nil
}

// GetFeeScheduleStats 获取费用缴费计划统计信息
func (dao *FeeScheduleDAO) GetFeeScheduleStats() (map[string]interface{}, error) {
	var stats map[string]interface{}

	// 获取总计划数
	var totalSchedules int64
	err := dao.db.Model(&model.PatentFeeSchedule{}).Count(&totalSchedules).Error
	if err != nil {
		return nil, err
	}

	// 获取有效计划数
	var activeSchedules int64
	err = dao.db.Model(&model.PatentFeeSchedule{}).Where("is_active = ?", true).Count(&activeSchedules).Error
	if err != nil {
		return nil, err
	}

	// 获取待缴费计划数
	var pendingSchedules int64
	err = dao.db.Model(&model.PatentFeeSchedule{}).Where("payment_status = ?", "pending").Count(&pendingSchedules).Error
	if err != nil {
		return nil, err
	}

	// 获取即将到期计划数（30天内）
	var upcomingSchedules int64
	thirtyDaysLater := time.Now().AddDate(0, 0, 30)
	err = dao.db.Model(&model.PatentFeeSchedule{}).Where("next_fee_due_date <= ? AND payment_status != ?", thirtyDaysLater, "expired").Count(&upcomingSchedules).Error
	if err != nil {
		return nil, err
	}

	// 获取已完成计划数（已缴费）
	var completedSchedules int64
	err = dao.db.Model(&model.PatentFeeSchedule{}).Where("payment_status = ?", "completed").Count(&completedSchedules).Error
	if err != nil {
		return nil, err
	}

	// 计算总费用金额
	var totalFeeAmount float64
	err = dao.db.Model(&model.PatentFeeSchedule{}).Select("COALESCE(SUM(total_fee_amount), 0)").Scan(&totalFeeAmount).Error
	if err != nil {
		return nil, err
	}

	// 计算已缴费金额
	var paidFeeAmount float64
	err = dao.db.Model(&model.PatentFeeSchedule{}).Select("COALESCE(SUM(paid_fee_amount), 0)").Scan(&paidFeeAmount).Error
	if err != nil {
		return nil, err
	}

	stats = map[string]interface{}{
		"totalSchedules":     totalSchedules,
		"activeSchedules":    activeSchedules,
		"pendingSchedules":   pendingSchedules,
		"upcomingSchedules":  upcomingSchedules,
		"completedSchedules": completedSchedules,
		"totalFeeAmount":     totalFeeAmount,
		"paidFeeAmount":      paidFeeAmount,
		"unpaidFeeAmount":    totalFeeAmount - paidFeeAmount,
	}

	return stats, nil
}
