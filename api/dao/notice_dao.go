package dao

import (
	"fmt"
	"io/ioutil"
	"os"
	"time"

	"patent-api/internal/model"

	"encoding/xml"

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
	Keyword              string     `json:"keyword"`              // 关键字搜索
	ShenqingBH           string     `json:"shenqingBH"`           // 申请号
	Tongzhismc           string     `json:"tongzhismc"`           // 通知书类型
	StartDate            *time.Time `json:"startDate"`            // 开始日期（发文日期）
	EndDate              *time.Time `json:"endDate"`              // 结束日期（发文日期）
	ApplicationStartDate *time.Time `json:"applicationStartDate"` // 申请开始日期
	ApplicationEndDate   *time.Time `json:"applicationEndDate"`   // 申请结束日期
	ReplyStartDate       *time.Time `json:"replyStartDate"`       // 答复开始日期
	ReplyEndDate         *time.Time `json:"replyEndDate"`         // 答复结束日期
	FeeReminderStartDate *time.Time `json:"feeReminderStartDate"` // 费用提醒开始日期
	FeeReminderEndDate   *time.Time `json:"feeReminderEndDate"`   // 费用提醒结束日期
	Status               string     `json:"status"`               // 状态
	Page                 int        `json:"page"`
	PageSize             int        `json:"pageSize"`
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

	// 发文日期范围搜索
	if query.StartDate != nil {
		db = db.Where("fawenrq >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		db = db.Where("fawenrq <= ?", query.EndDate)
	}

	// 申请日期范围搜索
	if query.ApplicationStartDate != nil {
		db = db.Where("shenqingr >= ?", query.ApplicationStartDate)
	}
	if query.ApplicationEndDate != nil {
		db = db.Where("shenqingr <= ?", query.ApplicationEndDate)
	}

	// 答复日期范围搜索
	if query.ReplyStartDate != nil {
		db = db.Where("dafurq >= ?", query.ReplyStartDate)
	}
	if query.ReplyEndDate != nil {
		db = db.Where("dafurq <= ?", query.ReplyEndDate)
	}

	// 状态搜索
	if query.Status != "" {
		db = db.Where("zhuangtai = ?", query.Status)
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

// GetAllNotices 获取所有通知书
func (d *NoticeDAO) GetAllNotices() ([]model.PatentNotice, error) {
	var notices []model.PatentNotice
	if err := d.db.Find(&notices).Error; err != nil {
		return nil, fmt.Errorf("获取所有通知书失败: %v", err)
	}
	return notices, nil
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

// GetExpiredNoticesStats 获取即将到期的通知书统计（分类统计）
func (d *NoticeDAO) GetExpiredNoticesStats() (map[string]interface{}, error) {
	var urgentCount int64   // 紧急到期 (≤3天)
	var upcomingCount int64 // 即将到期 (≤7天)
	var totalCount int64    // 总数

	// 紧急到期 (≤3天)
	if err := d.db.Model(&model.PatentNotice{}).
		Where("next_fee_due_days BETWEEN 0 AND 3").
		Count(&urgentCount).Error; err != nil {
		return nil, fmt.Errorf("获取紧急到期通知书数量失败: %v", err)
	}

	// 即将到期 (≤7天)
	if err := d.db.Model(&model.PatentNotice{}).
		Where("next_fee_due_days BETWEEN 0 AND 7").
		Count(&upcomingCount).Error; err != nil {
		return nil, fmt.Errorf("获取即将到期通知书数量失败: %v", err)
	}

	// 总数 (≤15天)
	if err := d.db.Model(&model.PatentNotice{}).
		Where("next_fee_due_days BETWEEN 0 AND 15").
		Count(&totalCount).Error; err != nil {
		return nil, fmt.Errorf("获取总到期通知书数量失败: %v", err)
	}

	return map[string]interface{}{
		"urgent":   urgentCount,   // 紧急到期 (≤3天)
		"upcoming": upcomingCount, // 即将到期 (≤7天)
		"total":    totalCount,    // 总数 (≤15天)
	}, nil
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

	// 15天内到期（基于距离缴费日天数 next_fee_due_days 字段）
	if err := d.db.Model(&model.PatentNotice{}).
		Where("next_fee_due_days BETWEEN 0 AND 15").
		Count(&expiredCount).Error; err != nil {
		return nil, fmt.Errorf("获取即将到期通知书数量失败: %v", err)
	}

	return map[string]interface{}{
		"total":   totalCount,
		"today":   todayCount,
		"expired": expiredCount,
	}, nil
}

// GetNoticeListWithDetails 获取通知书列表（包含详细信息、附件、XML文件信息，英文字段）
func (d *NoticeDAO) GetNoticeListWithDetails(query *NoticeListQuery) (*NoticeListResultEN, error) {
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

	// 发文日期范围搜索
	if query.StartDate != nil {
		db = db.Where("fawenrq >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		db = db.Where("fawenrq <= ?", query.EndDate)
	}

	// 答复日期范围搜索
	if query.ReplyStartDate != nil {
		db = db.Where("dafurq >= ?", query.ReplyStartDate)
	}
	if query.ReplyEndDate != nil {
		db = db.Where("dafurq <= ?", query.ReplyEndDate)
	}

	// 状态搜索
	if query.Status != "" {
		db = db.Where("zhuangtai = ?", query.Status)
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

	// 转换为英文响应结构并加载相关数据
	var responses []NoticeResponseEN
	for _, notice := range notices {
		// 转换基本信息
		response, err := ConvertToNoticeListResponse(notice, true)
		if err != nil {
			return nil, fmt.Errorf("转换通知书信息失败: %v", err)
		}

		// 尝试从DetailXML解析申请人和代理人信息
		applicantName, agentName, agencyName := d.parseApplicantAndAgentInfo(notice)
		response.ApplicantName = applicantName
		response.AgentName = agentName
		response.AgencyName = agencyName

		// 获取附件信息
		var attachments []model.PatentAttachment
		if err := d.db.Where("tongzhisid = ?", notice.TONGZHISID).Find(&attachments).Error; err == nil {
			var attachmentResponses []AttachmentResponse
			for _, attachment := range attachments {
				attachmentResponse, err := ConvertToAttachmentResponse(attachment)
				if err == nil {
					attachmentResponses = append(attachmentResponses, *attachmentResponse)
				}
			}
			response.Attachments = attachmentResponses
			response.AttachmentCount = len(attachmentResponses)
		}

		// 获取XML文件信息（容错处理）
		var xmlFiles []model.XMLFileInfo
		if err := d.db.Where("tongzhisid = ?", notice.TONGZHISID).Find(&xmlFiles).Error; err != nil {
			xmlFiles = []model.XMLFileInfo{} // 设置为空数组继续处理
		}

		var xmlResponses []XMLFileResponse
		for _, xmlFile := range xmlFiles {
			xmlResponse, err := ConvertToXMLFileResponse(xmlFile)
			if err == nil {
				xmlResponses = append(xmlResponses, *xmlResponse)
			}
		}
		response.XMLFiles = xmlResponses

		responses = append(responses, *response)
	}

	return &NoticeListResultEN{
		List:  responses,
		Total: total,
	}, nil
}

// parseApplicantAndAgentInfo 解析申请人和代理人信息
func (d *NoticeDAO) parseApplicantAndAgentInfo(notice model.PatentNotice) (string, string, string) {
	applicantName := ""
	agentName := ""
	agencyName := ""

	// 如果有DetailXML文件路径，尝试解析
	if notice.DetailXMLPath != "" {
		if detailInfo := d.parseDetailXMLFile(notice.DetailXMLPath); detailInfo != nil {
			// 提取申请人姓名（取第一个申请人）
			if applicantInfo, ok := detailInfo["applicant_info"].(map[string]interface{}); ok {
				if applicantNames, ok := applicantInfo["applicant_names"].([]map[string]interface{}); ok && len(applicantNames) > 0 {
					if name, ok := applicantNames[0]["name"].(string); ok {
						applicantName = name
					}
				}
			}

			// 提取代理人信息
			if patentAgency, ok := detailInfo["patent_agency"].(map[string]interface{}); ok {
				// 代理机构名称
				if name, ok := patentAgency["agency_name"].(string); ok {
					agencyName = name
				}

				// 代理人姓名（取第一个代理人）
				if agentInfos, ok := patentAgency["agent_infos"].([]map[string]interface{}); ok && len(agentInfos) > 0 {
					if name, ok := agentInfos[0]["agent_name"].(string); ok {
						agentName = name
					}
				}
			}
		}
	}

	return applicantName, agentName, agencyName
}

// parseDetailXMLFile 解析DetailXML文件
func (d *NoticeDAO) parseDetailXMLFile(xmlPath string) map[string]interface{} {
	// 检查文件是否存在
	if _, err := os.Stat(xmlPath); os.IsNotExist(err) {
		return nil
	}

	// 读取XML文件内容
	xmlContent, err := ioutil.ReadFile(xmlPath)
	if err != nil {
		return nil
	}

	// 解析XML内容
	return d.parseXMLContent(xmlContent)
}

// parseXMLContent 解析XML内容
func (d *NoticeDAO) parseXMLContent(xmlContent []byte) map[string]interface{} {
	// 使用现有的DetailXMLData结构解析
	var detailXML model.DetailXMLData
	if err := xml.Unmarshal(xmlContent, &detailXML); err != nil {
		return nil
	}

	// 转换为map格式
	result := make(map[string]interface{})

	// 申请人信息
	applicantInfo := make(map[string]interface{})
	var applicantNames []map[string]interface{}
	for _, applicant := range detailXML.ApplicantInfo.ApplicantName {
		applicantNames = append(applicantNames, map[string]interface{}{
			"name": applicant.Text,
			"seq":  applicant.Seq,
		})
	}
	applicantInfo["applicant_names"] = applicantNames
	result["applicant_info"] = applicantInfo

	// 代理机构信息
	patentAgency := make(map[string]interface{})
	patentAgency["agency_name"] = detailXML.PatentAgency.AgencyName.Text

	var agentInfos []map[string]interface{}
	for _, agent := range detailXML.PatentAgency.AgentInfo {
		agentInfos = append(agentInfos, map[string]interface{}{
			"agent_name": agent.AgentName.Text,
		})
	}
	patentAgency["agent_infos"] = agentInfos
	result["patent_agency"] = patentAgency

	return result
}

// GetNoticesWithFeeReminders 获取有费用提醒的通知书列表
func (d *NoticeDAO) GetNoticesWithFeeReminders(query *NoticeListQuery) (*NoticeListResult, error) {
	db := d.db.Model(&model.PatentNotice{}).Where("fee_reminder_date IS NOT NULL")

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
		db = db.Where("fee_reminder_date >= ?", query.StartDate)
	}
	if query.EndDate != nil {
		db = db.Where("fee_reminder_date <= ?", query.EndDate)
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
		Order("fee_reminder_date ASC").Find(&notices).Error; err != nil {
		return nil, fmt.Errorf("查询通知书列表失败: %v", err)
	}

	return &NoticeListResult{
		List:  notices,
		Total: total,
	}, nil
}

// GetUpcomingFeeReminders 获取即将到期的费用提醒
func (d *NoticeDAO) GetUpcomingFeeReminders(days int) ([]model.PatentNotice, error) {
	var notices []model.PatentNotice
	targetDate := time.Now().AddDate(0, 0, days)

	err := d.db.Where("fee_reminder_date IS NOT NULL AND fee_reminder_date <= ? AND fee_reminder_date >= ?",
		targetDate, time.Now()).
		Order("fee_reminder_date ASC").
		Find(&notices).Error

	if err != nil {
		return nil, fmt.Errorf("查询即将到期的费用提醒失败: %v", err)
	}

	return notices, nil
}

// UpdateFeeReminderInfo 更新费用提醒信息
func (d *NoticeDAO) UpdateFeeReminderInfo(noticeID uint, reminderDate *time.Time, reminderType string) error {
	return d.db.Model(&model.PatentNotice{}).
		Where("id = ?", noticeID).
		Updates(map[string]interface{}{
			"fee_reminder_date": reminderDate,
			"fee_reminder_type": reminderType,
			"updated_at":        time.Now(),
		}).Error
}

// GetFeeReminderStats 获取费用提醒统计信息
func (d *NoticeDAO) GetFeeReminderStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 总提醒数
	var totalReminders int64
	err := d.db.Model(&model.PatentNotice{}).
		Where("fee_reminder_date IS NOT NULL").
		Count(&totalReminders).Error
	if err != nil {
		return nil, fmt.Errorf("获取总提醒数失败: %v", err)
	}
	stats["total_reminders"] = totalReminders

	// 7天内到期
	var upcomingReminders int64
	targetDate := time.Now().AddDate(0, 0, 7)
	err = d.db.Model(&model.PatentNotice{}).
		Where("fee_reminder_date IS NOT NULL AND fee_reminder_date <= ? AND fee_reminder_date >= ?",
			targetDate, time.Now()).
		Count(&upcomingReminders).Error
	if err != nil {
		return nil, fmt.Errorf("获取即将到期提醒数失败: %v", err)
	}
	stats["upcoming_reminders"] = upcomingReminders

	// 已过期
	var expiredReminders int64
	err = d.db.Model(&model.PatentNotice{}).
		Where("fee_reminder_date IS NOT NULL AND fee_reminder_date < ?", time.Now()).
		Count(&expiredReminders).Error
	if err != nil {
		return nil, fmt.Errorf("获取已过期提醒数失败: %v", err)
	}
	stats["expired_reminders"] = expiredReminders

	// 按通知书类型统计
	var typeStats []struct {
		FeeReminderType string `json:"fee_reminder_type"`
		Count           int64  `json:"count"`
	}
	err = d.db.Model(&model.PatentNotice{}).
		Select("fee_reminder_type, COUNT(*) as count").
		Where("fee_reminder_date IS NOT NULL AND fee_reminder_type IS NOT NULL AND fee_reminder_type != ''").
		Group("fee_reminder_type").
		Find(&typeStats).Error
	if err != nil {
		return nil, fmt.Errorf("获取类型统计失败: %v", err)
	}
	stats["type_stats"] = typeStats

	return stats, nil
}

// UpdateNextFeeDueDays 更新距离下一个缴费日天数
func (d *NoticeDAO) UpdateNextFeeDueDays(noticeID uint, nextFeeDueDays int) error {
	if err := d.db.Model(&model.PatentNotice{}).Where("id = ?", noticeID).
		Update("next_fee_due_days", nextFeeDueDays).Error; err != nil {
		return fmt.Errorf("更新距离缴费日天数失败: %v", err)
	}
	return nil
}

// BatchUpdateNextFeeDueDays 批量更新距离下一个缴费日天数
func (d *NoticeDAO) BatchUpdateNextFeeDueDays() error {
	// 此功能已废弃，费用计划现在在XML解析时自动创建
	return nil
}
