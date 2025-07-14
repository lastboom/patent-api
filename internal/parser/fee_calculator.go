package parser

import (
	"fmt"
	"log"
	"patent-api/internal/model"
	"time"

	"gorm.io/gorm"
)

// PatentType 专利类型
type PatentType string

const (
	PatentTypeInvention    PatentType = "发明专利"
	PatentTypeUtilityModel PatentType = "实用新型专利"
	PatentTypeDesign       PatentType = "外观设计专利"
)

// FeeCalculator 专利费用计算器
type FeeCalculator struct {
	db *gorm.DB
}

// NewFeeCalculator 创建费用计算器
func NewFeeCalculator(db *gorm.DB) *FeeCalculator {
	return &FeeCalculator{db: db}
}

// PatentFeeInfo 专利费用信息
type PatentFeeInfo struct {
	ApplicationNumber string      // 申请号
	PatentType        PatentType  // 专利类型
	ApplicationDate   time.Time   // 申请日期
	GrantDate         *time.Time  // 授权日期
	AnnualFees        []AnnualFee // 年费信息
}

// AnnualFee 年费信息
type AnnualFee struct {
	Year             int       // 年费年度
	Amount           float64   // 费用金额
	DueDate          time.Time // 缴费截止日期
	GracePeriodEnd   time.Time // 宽展期截止日期
	RestorePeriodEnd time.Time // 恢复期截止日期
	Status           string    // 缴费状态
	Description      string    // 费用描述
}

// CalculateAnnualFees 计算专利年费
func (fc *FeeCalculator) CalculateAnnualFees(applicationNumber string, patentType PatentType, applicationDate time.Time, grantDate *time.Time) (*PatentFeeInfo, error) {
	log.Printf("🧮 开始计算专利年费 - 申请号: %s, 类型: %s", applicationNumber, patentType)

	feeInfo := &PatentFeeInfo{
		ApplicationNumber: applicationNumber,
		PatentType:        patentType,
		ApplicationDate:   applicationDate,
		GrantDate:         grantDate,
		AnnualFees:        []AnnualFee{},
	}

	// 根据专利类型计算保护期限
	protectionYears := fc.getProtectionYears(patentType)

	// 确定首次年费年度
	firstFeeYear := fc.getFirstFeeYear(patentType, applicationDate, grantDate)

	log.Printf("   保护期限: %d年, 首次年费年度: %d", protectionYears, firstFeeYear)

	// 计算每年的年费
	for year := firstFeeYear; year <= protectionYears; year++ {
		annualFee := fc.calculateYearlyFee(applicationNumber, patentType, year, applicationDate, grantDate)
		feeInfo.AnnualFees = append(feeInfo.AnnualFees, annualFee)
	}

	log.Printf("✅ 年费计算完成，共 %d 个年度", len(feeInfo.AnnualFees))
	return feeInfo, nil
}

// getProtectionYears 获取专利保护期限
func (fc *FeeCalculator) getProtectionYears(patentType PatentType) int {
	switch patentType {
	case PatentTypeInvention:
		return 20 // 发明专利保护期20年
	case PatentTypeUtilityModel:
		return 10 // 实用新型专利保护期10年
	case PatentTypeDesign:
		return 15 // 外观设计专利保护期15年（2021年新法）
	default:
		return 20 // 默认按发明专利处理
	}
}

// getFirstFeeYear 获取首次年费年度
func (fc *FeeCalculator) getFirstFeeYear(patentType PatentType, applicationDate time.Time, grantDate *time.Time) int {
	switch patentType {
	case PatentTypeInvention:
		// 发明专利：从授权日起算第一年年费
		if grantDate != nil {
			return fc.calculateYearFromDate(applicationDate, *grantDate) + 1
		}
		// 如果没有授权日期，默认从申请日第3年开始（一般审查期）
		return 3
	case PatentTypeUtilityModel, PatentTypeDesign:
		// 实用新型和外观设计：从申请日起算，第一年年费一般在授权时缴纳
		if grantDate != nil {
			return fc.calculateYearFromDate(applicationDate, *grantDate) + 1
		}
		// 如果没有授权日期，默认从申请日第2年开始
		return 2
	default:
		return 1
	}
}

// calculateYearFromDate 计算从申请日到指定日期的年数
func (fc *FeeCalculator) calculateYearFromDate(applicationDate, targetDate time.Time) int {
	years := targetDate.Year() - applicationDate.Year()

	// 如果目标日期的月日早于申请日期的月日，年数减1
	if targetDate.Month() < applicationDate.Month() ||
		(targetDate.Month() == applicationDate.Month() && targetDate.Day() < applicationDate.Day()) {
		years--
	}

	return years
}

// calculateYearlyFee 计算单年年费
func (fc *FeeCalculator) calculateYearlyFee(applicationNumber string, patentType PatentType, year int, applicationDate time.Time, grantDate *time.Time) AnnualFee {
	// 计算年费金额
	amount := fc.getFeeAmount(patentType, year)

	// 计算缴费截止日期
	dueDate := fc.calculateDueDate(applicationDate, year)

	// 计算宽展期截止日期（缴费截止日期后6个月）
	gracePeriodEnd := dueDate.AddDate(0, 6, 0)

	// 计算恢复期截止日期（宽展期后2个月）
	restorePeriodEnd := gracePeriodEnd.AddDate(0, 2, 0)

	// 确定缴费状态
	status := fc.determineFeeStatus(dueDate, gracePeriodEnd, restorePeriodEnd)

	return AnnualFee{
		Year:             year,
		Amount:           amount,
		DueDate:          dueDate,
		GracePeriodEnd:   gracePeriodEnd,
		RestorePeriodEnd: restorePeriodEnd,
		Status:           status,
		Description:      fmt.Sprintf("第%d年年费", year),
	}
}

// getFeeAmount 获取年费金额
func (fc *FeeCalculator) getFeeAmount(patentType PatentType, year int) float64 {
	// 中国专利年费标准（2021年）
	switch patentType {
	case PatentTypeInvention:
		return fc.getInventionFeeAmount(year)
	case PatentTypeUtilityModel:
		return fc.getUtilityModelFeeAmount(year)
	case PatentTypeDesign:
		return fc.getDesignFeeAmount(year)
	default:
		return 900.0 // 默认金额
	}
}

// getInventionFeeAmount 获取发明专利年费金额
func (fc *FeeCalculator) getInventionFeeAmount(year int) float64 {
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

// getUtilityModelFeeAmount 获取实用新型专利年费金额
func (fc *FeeCalculator) getUtilityModelFeeAmount(year int) float64 {
	switch {
	case year >= 1 && year <= 3:
		return 600.0
	case year >= 4 && year <= 5:
		return 900.0
	case year >= 6 && year <= 8:
		return 1200.0
	case year >= 9 && year <= 10:
		return 2000.0
	default:
		return 600.0
	}
}

// getDesignFeeAmount 获取外观设计专利年费金额
func (fc *FeeCalculator) getDesignFeeAmount(year int) float64 {
	switch {
	case year >= 1 && year <= 3:
		return 600.0
	case year >= 4 && year <= 5:
		return 900.0
	case year >= 6 && year <= 8:
		return 1200.0
	case year >= 9 && year <= 10:
		return 2000.0
	case year >= 11 && year <= 15:
		return 3000.0
	default:
		return 600.0
	}
}

// calculateDueDate 计算缴费截止日期
func (fc *FeeCalculator) calculateDueDate(applicationDate time.Time, year int) time.Time {
	// 年费缴费截止日期 = 申请日 + (year-1) 年
	dueDate := applicationDate.AddDate(year-1, 0, 0)

	// 如果是2月29日的申请日，需要特殊处理
	if applicationDate.Month() == 2 && applicationDate.Day() == 29 {
		// 在非闰年中，2月29日对应2月28日
		targetYear := dueDate.Year()
		if !fc.isLeapYear(targetYear) {
			dueDate = time.Date(targetYear, 2, 28,
				applicationDate.Hour(), applicationDate.Minute(), applicationDate.Second(),
				applicationDate.Nanosecond(), applicationDate.Location())
		}
	}

	return dueDate
}

// isLeapYear 判断是否为闰年
func (fc *FeeCalculator) isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// determineFeeStatus 确定缴费状态
func (fc *FeeCalculator) determineFeeStatus(dueDate, gracePeriodEnd, restorePeriodEnd time.Time) string {
	now := time.Now()

	if now.Before(dueDate) {
		return "待缴费"
	} else if now.Before(gracePeriodEnd) {
		return "宽展期"
	} else if now.Before(restorePeriodEnd) {
		return "恢复期"
	} else {
		return "已失效"
	}
}

// CalculateLateFee 计算滞纳金
func (fc *FeeCalculator) CalculateLateFee(originalAmount float64, dueDate time.Time, paymentDate time.Time) float64 {
	if paymentDate.Before(dueDate) || paymentDate.Equal(dueDate) {
		return 0.0 // 按时缴费或提前缴费，无滞纳金
	}

	// 计算逾期月数
	overdueDuration := paymentDate.Sub(dueDate)
	overdueMonths := int(overdueDuration.Hours() / (24 * 30)) // 粗略计算月数

	if overdueMonths <= 0 {
		return 0.0
	}

	// 滞纳金计算规则：每月按年费金额的5%计算，最高不超过年费金额
	lateFeeRate := 0.05
	lateFee := originalAmount * lateFeeRate * float64(overdueMonths)

	// 滞纳金不超过年费金额
	if lateFee > originalAmount {
		lateFee = originalAmount
	}

	return lateFee
}

// GenerateFeeSchedule 生成专利费用缴费计划
func (fc *FeeCalculator) GenerateFeeSchedule(applicationNumber string, patentType PatentType, applicationDate time.Time, grantDate *time.Time) error {
	log.Printf("📅 生成费用缴费计划 - 申请号: %s", applicationNumber)

	feeInfo, err := fc.CalculateAnnualFees(applicationNumber, patentType, applicationDate, grantDate)
	if err != nil {
		return fmt.Errorf("计算年费失败: %v", err)
	}

	// 在数据库中保存费用记录
	for _, annualFee := range feeInfo.AnnualFees {
		feeRecord := model.PatentFeeRecord{
			SHENQINGBH:       applicationNumber,
			PatentType:       string(patentType),
			FeeType:          "年费",
			FeeYear:          annualFee.Year,
			FeeAmount:        annualFee.Amount,
			DueDate:          annualFee.DueDate,
			GracePeriodEnd:   annualFee.GracePeriodEnd,
			RestorePeriodEnd: annualFee.RestorePeriodEnd,
			FeeStatus:        annualFee.Status,
		}

		// 检查是否已存在相同记录
		var existing model.PatentFeeRecord
		result := fc.db.Where("shenqingbh = ? AND fee_year = ? AND fee_type = ?",
			applicationNumber, annualFee.Year, "年费").First(&existing)

		if result.Error == gorm.ErrRecordNotFound {
			// 不存在，创建新记录
			if err := fc.db.Create(&feeRecord).Error; err != nil {
				log.Printf("⚠️  保存费用记录失败: %v", err)
			}
		} else if result.Error == nil {
			// 已存在，更新记录
			feeRecord.ID = existing.ID
			feeRecord.CreatedAt = existing.CreatedAt
			if err := fc.db.Save(&feeRecord).Error; err != nil {
				log.Printf("⚠️  更新费用记录失败: %v", err)
			}
		}
	}

	log.Printf("✅ 费用缴费计划生成完成")
	return nil
}

// CalculateSimpleFeeDeadline 简化的费用计算方法
// 参考Java版本 NotifyUploadServiceImpl.insertMedias() 中的逻辑：
// 申请日期 + 30天 = 缴费截止日期
func (fc *FeeCalculator) CalculateSimpleFeeDeadline(applicationDate time.Time) time.Time {
	return applicationDate.AddDate(0, 0, 30) // 申请日 + 30天
}

// CalculateNoticeDeadline 根据通知书类型计算截止日期
// 参考Java版本 NotifyUploadServiceImpl.translateDeadline() 方法
func (fc *FeeCalculator) CalculateNoticeDeadline(noticeType string, applicationDate time.Time) *time.Time {
	var deadlineDate time.Time

	switch noticeType {
	case "第一次审查意见通知书":
		// 申请日 + 4个月 + 15天
		deadlineDate = applicationDate.AddDate(0, 4, 15)
	case "第二次审查意见通知书", "第三次审查意见通知书", "第四审次审查意见通知书",
		"第N次审查意见通知书", "办理登记手续通知书", "缴费通知书":
		// 申请日 + 2个月 + 15天
		deadlineDate = applicationDate.AddDate(0, 2, 15)
	default:
		// 对于其他类型的通知书，不计算截止日期
		return nil
	}

	return &deadlineDate
}

// GenerateSimpleFeeSchedule 生成简化的费用计划
// 参考Java版本的简化逻辑
func (fc *FeeCalculator) GenerateSimpleFeeSchedule(applicationNumber, noticeType string, applicationDate time.Time) error {
	log.Printf("📅 生成简化费用计划 - 申请号: %s, 通知书类型: %s", applicationNumber, noticeType)

	// 1. 计算简单的缴费截止日期（申请日+30天）
	simpleDeadline := fc.CalculateSimpleFeeDeadline(applicationDate)

	// 2. 根据通知书类型计算专业截止日期
	noticeDeadline := fc.CalculateNoticeDeadline(noticeType, applicationDate)

	// 3. 选择使用的截止日期
	var finalDeadline time.Time
	if noticeDeadline != nil {
		finalDeadline = *noticeDeadline
		log.Printf("📋 使用通知书专业截止日期: %s", finalDeadline.Format("2006-01-02"))
	} else {
		finalDeadline = simpleDeadline
		log.Printf("📋 使用简化截止日期: %s", finalDeadline.Format("2006-01-02"))
	}

	// 4. 计算剩余天数
	remainingDays := int(time.Until(finalDeadline).Hours() / 24)
	if remainingDays < 0 {
		remainingDays = 0
	}

	// 5. 创建费用记录 (使用内部model包的结构)
	feeRecord := model.PatentFeeRecord{
		SHENQINGBH:    applicationNumber,
		PatentType:    "未确定", // 简化版本不区分专利类型
		FeeType:       "响应截止费用",
		FeeYear:       1,
		FeeAmount:     0, // 简化版本不计算具体金额
		DueDate:       finalDeadline,
		FeeStatus:     "pending",
		RemainingDays: remainingDays,
		Notes:         fmt.Sprintf("基于通知书类型：%s", noticeType),
	}

	// 6. 保存到数据库
	var existing model.PatentFeeRecord
	result := fc.db.Where("shenqingbh = ? AND fee_type = ?",
		applicationNumber, "响应截止费用").First(&existing)

	if result.Error == gorm.ErrRecordNotFound {
		// 不存在，创建新记录
		if err := fc.db.Create(&feeRecord).Error; err != nil {
			return fmt.Errorf("保存简化费用记录失败: %v", err)
		}
		log.Printf("✅ 创建简化费用记录成功")
	} else if result.Error == nil {
		// 已存在，更新记录
		feeRecord.ID = existing.ID
		feeRecord.CreatedAt = existing.CreatedAt
		if err := fc.db.Save(&feeRecord).Error; err != nil {
			return fmt.Errorf("更新简化费用记录失败: %v", err)
		}
		log.Printf("✅ 更新简化费用记录成功")
	} else {
		return fmt.Errorf("查询现有费用记录失败: %v", result.Error)
	}

	return nil
}

// CalculateNoticeReminderDate 计算通知书费用提醒日期
func (fc *FeeCalculator) CalculateNoticeReminderDate(noticeType string, applicationDate time.Time) *time.Time {
	log.Printf("🔔 计算费用提醒日期 - 通知书类型: %s, 申请日期: %s", noticeType, applicationDate.Format("2006-01-02"))

	var reminderDate time.Time

	// 根据通知书类型计算费用提醒日期
	switch noticeType {
	case "第一次审查意见通知书":
		// 申请日 + 4个月 + 15天
		reminderDate = applicationDate.AddDate(0, 4, 15)
	case "第二次审查意见通知书", "第三次审查意见通知书", "第四次审查意见通知书",
		"第二/三/四次审查意见通知书", "办理登记手续通知书", "缴费通知书":
		// 申请日 + 2个月 + 15天
		reminderDate = applicationDate.AddDate(0, 2, 15)
	default:
		// 其他类型通知书：申请日 + 30天
		reminderDate = applicationDate.AddDate(0, 0, 30)
	}

	log.Printf("✅ 费用提醒日期计算完成: %s", reminderDate.Format("2006-01-02"))
	return &reminderDate
}

// UpdateNoticeReminderInfo 更新通知书费用提醒信息
func (fc *FeeCalculator) UpdateNoticeReminderInfo(noticeID uint, noticeType string, applicationDate time.Time) error {
	// 计算费用提醒日期
	reminderDate := fc.CalculateNoticeReminderDate(noticeType, applicationDate)
	if reminderDate == nil {
		return fmt.Errorf("无法计算费用提醒日期")
	}

	// 更新数据库中的费用提醒信息
	err := fc.db.Model(&model.PatentNotice{}).
		Where("id = ?", noticeID).
		Updates(map[string]interface{}{
			"fee_reminder_date": reminderDate,
			"fee_reminder_type": noticeType,
			"updated_at":        time.Now(),
		}).Error

	if err != nil {
		return fmt.Errorf("更新费用提醒信息失败: %v", err)
	}

	log.Printf("✅ 成功更新费用提醒信息 - 通知书ID: %d, 提醒日期: %s", noticeID, reminderDate.Format("2006-01-02"))
	return nil
}

// BatchUpdateNoticeReminders 批量更新费用提醒信息
func (fc *FeeCalculator) BatchUpdateNoticeReminders() error {
	log.Printf("🔄 开始批量更新费用提醒信息...")

	// 查询所有有申请日期的通知书
	var notices []model.PatentNotice
	err := fc.db.Where("shenqingr IS NOT NULL AND tongzhismc IS NOT NULL AND tongzhismc != ''").
		Find(&notices).Error
	if err != nil {
		return fmt.Errorf("查询通知书失败: %v", err)
	}

	successCount := 0
	errorCount := 0

	for _, notice := range notices {
		if notice.SHENQINGR != nil {
			err := fc.UpdateNoticeReminderInfo(notice.ID, notice.TONGZHISMC, *notice.SHENQINGR)
			if err != nil {
				log.Printf("⚠️  更新通知书费用提醒失败 (ID: %d): %v", notice.ID, err)
				errorCount++
			} else {
				successCount++
			}
		}
	}

	log.Printf("✅ 批量更新完成 - 成功: %d, 失败: %d", successCount, errorCount)
	return nil
}
