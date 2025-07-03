package dao

import (
	"fmt"
	"time"

	"patent-api/internal/model"

	"gorm.io/gorm"
)

// NoticeDAO 通知书数据访问层
type NoticeDAO struct {
	db *gorm.DB
}

// NewNoticeDAO 创建通知书DAO
func NewNoticeDAO(db *gorm.DB) *NoticeDAO {
	return &NoticeDAO{db: db}
}

// NoticeListQuery 通知书列表查询参数
type NoticeListQuery struct {
	Keyword    string     `json:"keyword"`    // 关键字搜索
	ShenqingBH string     `json:"shenqingBH"` // 申请号
	Tongzhismc string     `json:"tongzhismc"` // 通知书类型
	StartDate  *time.Time `json:"startDate"`  // 开始日期
	EndDate    *time.Time `json:"endDate"`    // 结束日期
	Page       int        `json:"page"`
	PageSize   int        `json:"pageSize"`
}

// NoticeListResult 通知书列表结果
type NoticeListResult struct {
	List  []model.PatentNotice `json:"list"`
	Total int64                `json:"total"`
}

// GetNoticeList 获取通知书列表
func (d *NoticeDAO) GetNoticeList(query *NoticeListQuery) (*NoticeListResult, error) {
	db := d.db.Model(&model.PatentNotice{})

	// 关键字搜索
	if query.Keyword != "" {
		keyword := "%" + query.Keyword + "%"
		db = db.Where("famingmc LIKE ? OR shenqingbh LIKE ? OR tongzhisbh LIKE ?",
			keyword, keyword, keyword)
	}

	// 申请号搜索
	if query.ShenqingBH != "" {
		db = db.Where("shenqingbh = ?", query.ShenqingBH)
	}

	// 通知书类型搜索
	if query.Tongzhismc != "" {
		db = db.Where("tongzhismc LIKE ?", "%"+query.Tongzhismc+"%")
	}

	// 日期范围搜索
	if query.StartDate != nil {
		db = db.Where("fawenrq >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		db = db.Where("fawenrq <= ?", query.EndDate)
	}

	// 获取总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("获取通知书总数失败: %v", err)
	}

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	var notices []model.PatentNotice
	if err := db.Offset(offset).Limit(query.PageSize).
		Order("created_at DESC").Find(&notices).Error; err != nil {
		return nil, fmt.Errorf("查询通知书列表失败: %v", err)
	}

	return &NoticeListResult{
		List:  notices,
		Total: total,
	}, nil
}

// GetNoticeByID 根据ID获取通知书详情
func (d *NoticeDAO) GetNoticeByID(id uint) (*model.PatentNotice, error) {
	var notice model.PatentNotice
	if err := d.db.First(&notice, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("通知书不存在")
		}
		return nil, fmt.Errorf("查询通知书详情失败: %v", err)
	}
	return &notice, nil
}

// GetNoticeByTongzhisbh 根据通知书编号获取通知书
func (d *NoticeDAO) GetNoticeByTongzhisbh(tongzhisbh string) (*model.PatentNotice, error) {
	var notice model.PatentNotice
	if err := d.db.Where("tongzhisbh = ?", tongzhisbh).First(&notice).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("通知书不存在")
		}
		return nil, fmt.Errorf("查询通知书失败: %v", err)
	}
	return &notice, nil
}

// GetNoticeByTongzhisid 根据通知书ID获取通知书
func (d *NoticeDAO) GetNoticeByTongzhisid(tongzhisid string) (*model.PatentNotice, error) {
	var notice model.PatentNotice
	if err := d.db.Where("tongzhisid = ?", tongzhisid).First(&notice).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("通知书不存在")
		}
		return nil, fmt.Errorf("查询通知书失败: %v", err)
	}
	return &notice, nil
}

// GetNoticeAttachments 获取通知书附件（通过编号）
func (d *NoticeDAO) GetNoticeAttachments(tongzhisbh string) ([]model.PatentAttachment, error) {
	var attachments []model.PatentAttachment
	if err := d.db.Where("tongzhisbh = ?", tongzhisbh).Find(&attachments).Error; err != nil {
		return nil, fmt.Errorf("查询通知书附件失败: %v", err)
	}
	return attachments, nil
}

// GetNoticeAttachmentsByTongzhisid 获取通知书附件（通过通知书ID）
func (d *NoticeDAO) GetNoticeAttachmentsByTongzhisid(tongzhisid string) ([]model.PatentAttachment, error) {
	var attachments []model.PatentAttachment
	if err := d.db.Where("tongzhisid = ?", tongzhisid).Find(&attachments).Error; err != nil {
		return nil, fmt.Errorf("查询通知书附件失败: %v", err)
	}
	return attachments, nil
}

// GetExpiredNotices 获取即将到期的通知书
func (d *NoticeDAO) GetExpiredNotices(days int) ([]model.PatentNotice, error) {
	// 计算即将到期的日期
	expireDate := time.Now().AddDate(0, 0, days)

	var notices []model.PatentNotice
	if err := d.db.Where("dafurq IS NOT NULL AND dafurq <= ? AND dafurq >= ?",
		expireDate, time.Now()).Find(&notices).Error; err != nil {
		return nil, fmt.Errorf("查询即将到期通知书失败: %v", err)
	}

	return notices, nil
}

// UpdateNoticeStatus 更新通知书状态
func (d *NoticeDAO) UpdateNoticeStatus(id uint, status string) error {
	if err := d.db.Model(&model.PatentNotice{}).Where("id = ?", id).
		Update("zhuangtai", status).Error; err != nil {
		return fmt.Errorf("更新通知书状态失败: %v", err)
	}
	return nil
}

// DeleteNotice 删除通知书（软删除）
func (d *NoticeDAO) DeleteNotice(id uint) error {
	if err := d.db.Model(&model.PatentNotice{}).Where("id = ?", id).
		Update("shifousc", "1").Error; err != nil {
		return fmt.Errorf("删除通知书失败: %v", err)
	}
	return nil
}

// GetNoticeStats 获取通知书统计信息
func (d *NoticeDAO) GetNoticeStats() (map[string]interface{}, error) {
	var totalCount int64
	var todayCount int64
	var expiredCount int64

	// 总数量
	if err := d.db.Model(&model.PatentNotice{}).Where("shifousc != '1'").Count(&totalCount).Error; err != nil {
		return nil, fmt.Errorf("获取通知书总数失败: %v", err)
	}

	// 今日新增
	today := time.Now().Format("2006-01-02")
	if err := d.db.Model(&model.PatentNotice{}).
		Where("DATE(created_at) = ? AND shifousc != '1'", today).
		Count(&todayCount).Error; err != nil {
		return nil, fmt.Errorf("获取今日新增通知书数量失败: %v", err)
	}

	// 7天内到期
	expireDate := time.Now().AddDate(0, 0, 7)
	if err := d.db.Model(&model.PatentNotice{}).
		Where("dafurq IS NOT NULL AND dafurq <= ? AND dafurq >= ? AND shifousc != '1'",
			expireDate, time.Now()).
		Count(&expiredCount).Error; err != nil {
		return nil, fmt.Errorf("获取即将到期通知书数量失败: %v", err)
	}

	return map[string]interface{}{
		"total":   totalCount,
		"today":   todayCount,
		"expired": expiredCount,
	}, nil
}
