package parser

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"patent-api/internal/model"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
	"gorm.io/gorm"
)

// XML解析专用结构体 - 不与model包冲突
type PatentListXML struct {
	XMLName     xml.Name `xml:"data-bus"`
	Fawenxlh    string   `xml:"FAWENXLH"`
	Tongzhisid  string   `xml:"TONGZHISID"`
	Qianzhangbj string   `xml:"QIANZHANGBJ"`
	TongzhiInfo struct {
		Qianmingxx struct {
			Qianmingxx string `xml:"QIANMINGXX"`
		} `xml:"QIANMINGXX"`
		Shuxingxx struct {
			Anjuanh     string `xml:"ANJUANH"`
			Shenqingr   string `xml:"SHENQINGR"`
			Faminglx    string `xml:"FAMINGLX"`
			Zipbid      string `xml:"ZIPBID"`
			Tongzhisbm  string `xml:"TONGZHISBM"`
			Tongzhismc  string `xml:"TONGZHISMC"`
			Fawenr      string `xml:"FAWENR"`
			Shenqingh   string `xml:"SHENQINGH"`
			Famingmc    string `xml:"FAMINGMC"`
			Qixian      string `xml:"QIXIAN"`
			Neibubh     string `xml:"NEIBUBH"`
			ShoucinfoNd string `xml:"SHOUCINF_ND"`
		} `xml:"SHUXINGXX"`
	} `xml:"TONGZHISXJ"`
	FujianList []PatentFujian `xml:"WJFJXX>WJFJ"`
}

type PatentFujian struct {
	Wenjianmc   string `xml:"WENJIANMC"`
	Wenjianys   string `xml:"WENJIANYS"`
	Wenjianlx   string `xml:"WENJIANLX"`
	Wenjianlxdm string `xml:"WENJIANLXDM"`
	Wenjiandx   string `xml:"WENJIANDX"`
	Wenjianpath string `xml:"WENJIANPATH"`
}

// PatentDetailXML 原有的详情XML格式
type PatentDetailXML struct {
	XMLName    xml.Name           `xml:"root"`
	Shenqingr  []PatentShenqingr  `xml:"SHENQINGR"`
	Dailir     []PatentDailir     `xml:"DAILIR"`
	Additional []PatentAdditional `xml:"ADDITIONAL"`
}

// PatentNoticeDetailXML 通知书详情XML格式
type PatentNoticeDetailXML struct {
	XMLName           xml.Name `xml:"cn_notice_info"`
	NoticeName        string   `xml:"notice_name"`
	ApplicationNumber string   `xml:"application_number"`
	InventionTitle    string   `xml:"invention_title"`
	NoticeInfo        struct {
		NoticeSentSerial string `xml:"notice_sent_serial"`
		NoticeSentDate   string `xml:"notice_sent_date"`
		NoticeSentType   string `xml:"notice_sent_type"`
	} `xml:"notice_sent"`
	ApplicantInfo struct {
		ApplicantNames []struct {
			Name string `xml:",chardata"`
			Seq  string `xml:"seq,attr"`
		} `xml:"applicant_name"`
	} `xml:"applicant_info"`
	PatentAgency struct {
		AgencyName string `xml:"agency_name"`
		AgencyCode string `xml:"agency_code"`
		AgentInfos []struct {
			AgentName   string `xml:"agent_name"`
			AgentWorkid string `xml:"agent_workid"`
			AgentPhone  string `xml:"agent_phone"`
			Seq         string `xml:"seq,attr"`
		} `xml:"agent_info"`
	} `xml:"patent_agency"`
}

type PatentShenqingr struct {
	Name string `xml:",chardata"`
}

type PatentDailir struct {
	Name string `xml:",chardata"`
}

type PatentAdditional struct {
	Key   string `xml:",attr"`
	Value string `xml:",chardata"`
}

// PatentParseStats 解析统计
type PatentParseStats struct {
	TotalXMLFiles    int `json:"total_xml_files"`
	ParseSuccess     int `json:"parse_success"`
	ParseFailed      int `json:"parse_failed"`
	TotalNotices     int `json:"total_notices"`
	TotalAttachments int `json:"total_attachments"`
	TotalDetails     int `json:"total_details"`
}

// PatentParser 专利解析器
type PatentParser struct {
	db    *gorm.DB
	stats PatentParseStats
}

// NewPatentParser 创建新的专利解析器
func NewPatentParser(db *gorm.DB) *PatentParser {
	return &PatentParser{
		db:    db,
		stats: PatentParseStats{},
	}
}

// ParseDirectory 解析目录下的所有专利文件
func (p *PatentParser) ParseDirectory(dirPath string) error {
	fmt.Println("=== 开始解析专利文件 ===")

	// 检查是否是新版结构（包含数字命名的目录）
	hasNewStructure, err := p.detectNewStructure(dirPath)
	if err != nil {
		log.Printf("检测目录结构失败: %v", err)
		hasNewStructure = false
	}

	if hasNewStructure {
		log.Printf("🔍 检测到新版通知书结构，使用新版解析模式")
		return p.parseNewStructureDirectory(dirPath)
	} else {
		log.Printf("🔍 检测到传统通知书结构，使用传统解析模式")
		return p.parseTraditionalDirectory(dirPath)
	}
}

// detectNewStructure 检测是否是新版目录结构
func (p *PatentParser) detectNewStructure(dirPath string) (bool, error) {
	entries, err := ioutil.ReadDir(dirPath)
	if err != nil {
		return false, fmt.Errorf("读取目录失败: %v", err)
	}

	var hasNumericDir bool
	var hasProcessedDir bool
	var hasTraditionalXML bool

	for _, entry := range entries {
		if entry.IsDir() {
			// 检查是否有纯数字命名的目录
			if p.isNumericFileName(entry.Name()) {
				hasNumericDir = true
				// 检查数字目录下是否有processed子目录
				processedPath := filepath.Join(dirPath, entry.Name(), "processed")
				if _, err := os.Stat(processedPath); err == nil {
					hasProcessedDir = true
				}
			}
		} else {
			// 检查是否有传统的XML文件
			if strings.HasSuffix(strings.ToLower(entry.Name()), ".xml") {
				hasTraditionalXML = true
			}
		}
	}

	// 如果有数字目录且有processed子目录，判断为新版结构
	return hasNumericDir && hasProcessedDir && !hasTraditionalXML, nil
}

// parseNewStructureDirectory 解析新版结构目录
func (p *PatentParser) parseNewStructureDirectory(dirPath string) error {
	log.Printf("📋 开始解析新版结构目录: %s", dirPath)

	// 遍历数字命名的目录
	entries, err := ioutil.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("读取目录失败: %v", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		// 检查是否是纯数字命名的目录（发文序列号）
		if p.isNumericFileName(entry.Name()) {
			serialNumber := entry.Name()
			serialDir := filepath.Join(dirPath, serialNumber)

			log.Printf("🔍 处理发文序列号目录: %s", serialNumber)

			// 查找processed子目录
			processedDir := filepath.Join(serialDir, "processed")
			if _, err := os.Stat(processedDir); err == nil {
				// 解析processed目录
				if err := p.parseProcessedDirectory(processedDir, serialNumber); err != nil {
					log.Printf("解析processed目录失败 %s: %v", serialNumber, err)
					p.stats.ParseFailed++
				} else {
					log.Printf("✅ 成功处理发文序列号: %s", serialNumber)
					p.stats.ParseSuccess++
				}
			} else {
				// 直接解析发文序列号目录
				if err := p.parseSerialNumberDirectory(serialDir, serialNumber); err != nil {
					log.Printf("解析发文序列号目录失败 %s: %v", serialNumber, err)
					p.stats.ParseFailed++
				} else {
					log.Printf("✅ 成功处理发文序列号: %s", serialNumber)
					p.stats.ParseSuccess++
				}
			}
			p.stats.TotalXMLFiles++
		}
	}

	fmt.Println("=== 新版结构解析完成 ===")
	p.printStats()
	return nil
}

// parseTraditionalDirectory 解析传统结构目录
func (p *PatentParser) parseTraditionalDirectory(dirPath string) error {
	// 遍历输出目录
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 只处理目录
		if !info.IsDir() {
			return nil
		}

		// 跳过根目录
		if path == dirPath {
			return nil
		}

		// 检查是否是通知书目录（包含list.xml）
		listXMLPath := filepath.Join(path, "list.xml")
		if _, err := os.Stat(listXMLPath); os.IsNotExist(err) {
			return nil
		}

		// 解析单个通知书目录
		fmt.Printf("正在处理通知书目录: %s\n", info.Name())
		err = p.parseNoticeDirectory(path, info.Name())
		if err != nil {
			fmt.Printf("解析通知书目录 %s 失败: %v\n", info.Name(), err)
			p.stats.ParseFailed++
		} else {
			fmt.Printf("成功处理通知书: %s\n", info.Name())
			p.stats.ParseSuccess++
		}
		p.stats.TotalXMLFiles++

		return nil
	})

	if err != nil {
		return fmt.Errorf("遍历目录失败: %v", err)
	}

	fmt.Println("=== 传统结构解析完成 ===")
	p.printStats()
	return nil
}

// parseProcessedDirectory 解析processed目录
func (p *PatentParser) parseProcessedDirectory(processedDir, serialNumber string) error {
	log.Printf("📋 解析processed目录: %s", processedDir)

	// 查找list.xml文件
	listXMLPath := filepath.Join(processedDir, "list.xml")
	if _, err := os.Stat(listXMLPath); os.IsNotExist(err) {
		return fmt.Errorf("未找到list.xml文件")
	}

	// 解析list.xml
	listData, err := p.parseListXML(listXMLPath)
	if err != nil {
		return fmt.Errorf("解析list.xml失败: %v", err)
	}

	// 查找PDF文件
	var pdfFilePath string
	files, err := ioutil.ReadDir(processedDir)
	if err != nil {
		return fmt.Errorf("读取processed目录失败: %v", err)
	}

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(strings.ToLower(file.Name()), ".pdf") {
			pdfFilePath = filepath.Join(processedDir, file.Name())
			break
		}
	}

	// 转换相对路径
	relativeListXML := strings.TrimPrefix(listXMLPath, "./")
	relativePdfFile := ""
	if pdfFilePath != "" {
		relativePdfFile = strings.TrimPrefix(pdfFilePath, "./")
	}

	// 创建简化的通知书记录（新版结构）
	if err := p.saveNewStructureToDatabase(listData, relativeListXML, relativePdfFile, serialNumber); err != nil {
		return fmt.Errorf("保存新版结构数据失败: %v", err)
	}

	return nil
}

// parseSerialNumberDirectory 解析发文序列号目录
func (p *PatentParser) parseSerialNumberDirectory(serialDir, serialNumber string) error {
	log.Printf("📋 解析发文序列号目录: %s", serialNumber)

	var listFile, pdfFile string
	var noticeCode string

	// 遍历目录查找文件
	err := filepath.Walk(serialDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		fileName := info.Name()
		ext := strings.ToLower(filepath.Ext(fileName))

		// 查找list文件
		if strings.Contains(strings.ToLower(fileName), "list") {
			listFile = path
		}

		// 查找PDF文件（数字+.pdf格式）
		if ext == ".pdf" {
			baseName := strings.TrimSuffix(fileName, ".pdf")
			if p.isNumericFileName(baseName) {
				pdfFile = path
				noticeCode = baseName
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("遍历发文序列号目录失败: %v", err)
	}

	// 如果没有找到list文件，创建一个简化的list结构
	if listFile == "" {
		if err := p.createSimplifiedListXML(serialDir, serialNumber, noticeCode); err != nil {
			log.Printf("创建简化list.xml失败: %v", err)
		}
		listFile = filepath.Join(serialDir, "list.xml")
	}

	// 解析list.xml
	listData, err := p.parseListXML(listFile)
	if err != nil {
		return fmt.Errorf("解析list.xml失败: %v", err)
	}

	// 转换相对路径
	relativeListXML := strings.TrimPrefix(listFile, "./")
	relativePdfFile := ""
	if pdfFile != "" {
		relativePdfFile = strings.TrimPrefix(pdfFile, "./")
	}

	// 保存到数据库
	if err := p.saveNewStructureToDatabase(listData, relativeListXML, relativePdfFile, serialNumber); err != nil {
		return fmt.Errorf("保存数据失败: %v", err)
	}

	return nil
}

// isNumericFileName 检查文件名是否为纯数字
func (p *PatentParser) isNumericFileName(filename string) bool {
	if len(filename) == 0 {
		return false
	}

	for _, char := range filename {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

// createSimplifiedListXML 创建简化的list.xml文件
func (p *PatentParser) createSimplifiedListXML(serialDir, serialNumber, noticeCode string) error {
	// 根据通知书编码获取通知书名称
	noticeName := p.getNoticeNameByCode(noticeCode)
	if noticeName == "" {
		noticeName = "未知通知书"
	}

	// 创建简化的XML内容
	xmlContent := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<data-bus>
    <FAWENXLH>%s</FAWENXLH>
    <TONGZHISID>%s</TONGZHISID>
    <QIANZHANGBJ>0</QIANZHANGBJ>
    <TONGZHISXJ>
        <QIANMINGXX>
            <QIANMINGXX></QIANMINGXX>
        </QIANMINGXX>
        <SHUXINGXX>
            <ANJUANH></ANJUANH>
            <SHENQINGR></SHENQINGR>
            <FAMINGLX></FAMINGLX>
            <ZIPBID></ZIPBID>
            <TONGZHISBM>%s</TONGZHISBM>
            <TONGZHISMC>%s</TONGZHISMC>
            <FAWENR>%s</FAWENR>
            <SHENQINGH></SHENQINGH>
            <FAMINGMC></FAMINGMC>
            <QIXIAN></QIXIAN>
            <NEIBUBH></NEIBUBH>
            <SHOUCINF_ND></SHOUCINF_ND>
        </SHUXINGXX>
    </TONGZHISXJ>
    <WJFJXX>
    </WJFJXX>
</data-bus>`, serialNumber, serialNumber, noticeCode, noticeName, time.Now().Format("20060102"))

	// 写入文件
	listXMLPath := filepath.Join(serialDir, "list.xml")
	return ioutil.WriteFile(listXMLPath, []byte(xmlContent), 0644)
}

// getNoticeNameByCode 根据通知书编码获取通知书名称
func (p *PatentParser) getNoticeNameByCode(code string) string {
	// 通知书编码映射表
	noticeMap := map[string]string{
		"200101": "专利申请受理通知书",
		"200021": "费用减缴审批通知书",
		"200602": "办理登记手续通知书",
		"200028": "手续合格通知书",
		"200701": "缴费通知书",
		"210401": "第一次审查意见通知书",
		"400002": "实用新型专利证书",
		"210304": "发明专利申请初步审查合格通知书",
		"220302": "第N次补正通知书",
		"220301": "第N次审查意见通知书",
		"210308": "发明专利申请公布及进入实质审查通知书",
		"210403": "第N次审查意见通知书",
		"200103": "缴纳申请费通知书",
		"210305": "发明专利申请公布通知书",
		"200020": "审查业务专用函",
		"200023": "视为未提出通知书",
		"200022": "视为撤回通知书",
		"200702": "专利权终止通知书",
		"210407": "驳回决定",
		"200305": "驳回决定",
		"230301": "第N次补正通知书",
		"210302": "补正通知书",
		"400003": "外观设计专利证书",
		"200601": "视为放弃取得专利权通知书",
		"200026": "恢复权利请求审批通知书",
		"230302": "第N次审查意见通知书",
		"210307": "发明专利申请进入实质审查阶段通知书",
		"200029": "办理手续补正通知书",
		"400001": "发明专利证书",
		"200027": "退款审批通知书",
		"200301": "重新确定申请日通知书",
		"200032": "办理恢复权利手续补正通知书",
		"200905": "复审请求受理通知书",
		"200025": "修改更正通知书",
		"200912": "复审决定书（首页）",
		"200024": "延长期限审批通知书",
		"200031": "补缴费用通知书",
		"210306": "实审请求期限届满前通知书",
		"200047": "专利申请停止优先审查通知书",
		"200102": "文件不受理通知书",
		"200913": "复审案件结案通知书",
	}

	return noticeMap[code]
}

// saveNewStructureToDatabase 保存新版结构数据到数据库
func (p *PatentParser) saveNewStructureToDatabase(listData *PatentListXML, listXMLPath, pdfFilePath, serialNumber string) error {
	now := time.Now()

	// 解析发文日期
	var fawenrq *time.Time
	if listData.TongzhiInfo.Shuxingxx.Fawenr != "" {
		if parsedTime, err := time.Parse("20060102", listData.TongzhiInfo.Shuxingxx.Fawenr); err == nil {
			fawenrq = &parsedTime
		}
	}

	// 解析申请日期
	var shenqingr *time.Time
	if listData.TongzhiInfo.Shuxingxx.Shenqingr != "" {
		if parsedTime, err := time.Parse("20060102", listData.TongzhiInfo.Shuxingxx.Shenqingr); err == nil {
			shenqingr = &parsedTime
		}
	}

	// 计算答复日期（新版结构）：发文日期 + 期限天数
	var dafurq *time.Time
	if fawenrq != nil && listData.TongzhiInfo.Shuxingxx.Qixian != "" {
		if qixianDays, err := strconv.Atoi(listData.TongzhiInfo.Shuxingxx.Qixian); err == nil && qixianDays > 0 {
			dafurqTime := fawenrq.AddDate(0, 0, qixianDays)
			dafurq = &dafurqTime
			log.Printf("✅ 新版结构计算答复日期: %s + %d天 = %s",
				fawenrq.Format("2006-01-02"), qixianDays, dafurq.Format("2006-01-02"))
		}
	}

	// 计算费用提醒日期
	var feeReminderDate *time.Time
	var feeReminderType string
	if dafurq != nil && listData.TongzhiInfo.Shuxingxx.Tongzhismc != "" {
		// 只处理专利证书类型
		tempNotice := &model.PatentNotice{
			TONGZHISMC:  listData.TongzhiInfo.Shuxingxx.Tongzhismc,
			SHENQINGR:   shenqingr,
			QIANZHANGBJ: listData.Qianzhangbj,
		}
		if p.isPatentCertificate(tempNotice) {
			feeReminderDate = p.calculatePatentCertificateReminder(*shenqingr)
			feeReminderType = listData.TongzhiInfo.Shuxingxx.Tongzhismc
		}
	} else if shenqingr != nil && listData.TongzhiInfo.Shuxingxx.Tongzhismc != "" {
		// 只处理专利证书类型
		tempNotice := &model.PatentNotice{
			TONGZHISMC:  listData.TongzhiInfo.Shuxingxx.Tongzhismc,
			SHENQINGR:   shenqingr,
			QIANZHANGBJ: listData.Qianzhangbj,
		}
		if p.isPatentCertificate(tempNotice) {
			feeReminderDate = p.calculatePatentCertificateReminder(*shenqingr)
			feeReminderType = listData.TongzhiInfo.Shuxingxx.Tongzhismc
		}
	}

	// 创建通知书记录
	notice := &model.PatentNotice{
		TONGZHISBH:        listData.TongzhiInfo.Shuxingxx.Tongzhisbm,
		TONGZHISID:        listData.Tongzhisid,
		TONGZHISDM:        listData.TongzhiInfo.Shuxingxx.Tongzhisbm,
		TONGZHISMC:        listData.TongzhiInfo.Shuxingxx.Tongzhismc,
		FAMINGMC:          listData.TongzhiInfo.Shuxingxx.Famingmc,
		FAWENXLH:          listData.Fawenxlh,
		SHENQINGBH:        listData.TongzhiInfo.Shuxingxx.Shenqingh,
		SHENQINGR:         shenqingr,
		FAWENRQ:           fawenrq,
		DAFURQ:            dafurq, // 新版结构的答复日期
		ReminderDate:      feeReminderDate,
		ReminderType:      feeReminderType,
		QIANMINGXX:        listData.TongzhiInfo.Qianmingxx.Qianmingxx,
		XIAZAIRQ:          now.Format("20060102"),
		XIAZAICS:          "1",
		ZHUANGTAI:         "待处理",
		SHIFOUSC:          "0",
		DaoChuZT:          "pending",
		NEIBUBH:           listData.TongzhiInfo.Shuxingxx.Neibubh,
		ShouCiNFND:        listData.TongzhiInfo.Shuxingxx.ShoucinfoNd,
		QIANZHANGBJ:       listData.Qianzhangbj,
		ListXMLPath:       listXMLPath,
		DetailXMLPath:     "", // 新版结构没有详情XML
		ZipFilePath:       "", // 新版结构没有ZIP文件
		SignatureFilePath: "", // 新版结构没有签名文件
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// 如果是专利，自动设置提醒类型和提醒日期
	if p.isPatentNotice(notice) {
		// 设置提醒类型
		notice.ReminderType = "缴费"
		// 计算提醒日期（如申请日+1个月-提前天数，这里假设提前15天）
		if notice.SHENQINGR != nil {
			reminderDays := 15
			reminderDate := notice.SHENQINGR.AddDate(0, 1, -reminderDays)
			notice.ReminderDate = &reminderDate
		}
	}

	// 处理通知书记录
	if err := p.handleNoticeUpsert(notice); err != nil {
		return fmt.Errorf("保存通知书失败: %v", err)
	}
	p.stats.TotalNotices++

	// 如果有PDF文件，保存附件记录
	if pdfFilePath != "" {
		if err := p.saveNewStructureAttachment(notice.TONGZHISID, notice.TONGZHISBH, pdfFilePath); err != nil {
			log.Printf("保存PDF附件失败: %v", err)
		} else {
			p.stats.TotalAttachments++
		}
	}

	// 生成统一提醒
	if err := p.generateUnifiedReminders(notice); err != nil {
		log.Printf("⚠️ 生成统一提醒失败: %v", err)
		// 不影响主流程，只记录错误
	}

	return nil
}

// saveNewStructureAttachment 保存新版结构的附件
func (p *PatentParser) saveNewStructureAttachment(tongzhisid, tongzhisbh, pdfFilePath string) error {
	// 获取文件信息
	fileInfo, err := os.Stat(pdfFilePath)
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %v", err)
	}

	// 创建附件记录
	attachment := &model.PatentAttachment{
		FUJIANBH:     fmt.Sprintf("%s_%s", tongzhisid, filepath.Base(pdfFilePath)), // 生成唯一的附件编号
		TONGZHISID:   tongzhisid,
		TONGZHISBH:   tongzhisbh,
		WENJIANLX:    "通知书正文",
		FUJIANLX:     "PDF",
		FUJIANMC:     filepath.Base(pdfFilePath),
		WENJIANBH:    filepath.Base(pdfFilePath),
		CHUANGJIANRQ: time.Now().Format("20060102"),
		FUJIANDX:     fmt.Sprintf("%d", fileInfo.Size()),
		FilePath:     pdfFilePath,
		RelativePath: strings.TrimPrefix(pdfFilePath, "./"),
		FileExists:   true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 检查是否已存在
	var existingAttachment model.PatentAttachment
	result := p.db.Where("tongzhisid = ? AND fujianmc = ?", tongzhisid, attachment.FUJIANMC).First(&existingAttachment)

	if result.Error == nil {
		// 更新现有记录
		attachment.ID = existingAttachment.ID
		attachment.CreatedAt = existingAttachment.CreatedAt
		return p.db.Save(attachment).Error
	} else if result.Error == gorm.ErrRecordNotFound {
		// 插入新记录
		return p.db.Create(attachment).Error
	} else {
		return result.Error
	}
}

// GetStats 获取统计信息
func (p *PatentParser) GetStats() PatentParseStats {
	return p.stats
}

// printStats 打印统计信息
func (p *PatentParser) printStats() {
	statsJSON, _ := json.MarshalIndent(p.stats, "", "  ")
	fmt.Printf("统计信息:\n%s\n", string(statsJSON))
}

// parseNoticeDirectory 解析单个通知书目录
func (p *PatentParser) parseNoticeDirectory(dirPath, dirName string) error {
	// 解析list.xml
	listXMLPath := filepath.Join(dirPath, "list.xml")
	listData, err := p.parseListXML(listXMLPath)
	if err != nil {
		return fmt.Errorf("解析list.xml失败: %v", err)
	}

	// 查找detail.xml
	var detailXMLPath string
	detailFiles := []string{"detail.xml", "Detail.xml", "DETAIL.xml"}
	for _, filename := range detailFiles {
		testPath := filepath.Join(dirPath, filename)
		if _, err := os.Stat(testPath); err == nil {
			detailXMLPath = testPath
			break
		}
	}

	// 查找通知书详情XML文件（格式：dirName_xxxxxxx.xml）
	var noticeDetailXMLPath string

	// 检查子目录: dirPath/dirName/
	subDirPath := filepath.Join(dirPath, dirName)
	if _, err := os.Stat(subDirPath); err == nil {
		subFiles, _ := ioutil.ReadDir(subDirPath)
		for _, subFile := range subFiles {
			if !subFile.IsDir() && strings.HasSuffix(strings.ToLower(subFile.Name()), ".xml") &&
				strings.Contains(subFile.Name(), dirName) && subFile.Name() != "list.xml" {
				noticeDetailXMLPath = filepath.Join(subDirPath, subFile.Name())
				fmt.Printf("找到详情XML文件: %s\n", noticeDetailXMLPath)
				break
			}
		}
	}

	// 解析detail.xml（如果存在）
	var detailData *PatentDetailXML
	if detailXMLPath != "" {
		detailData, err = p.parseDetailXML(detailXMLPath)
		if err != nil {
			log.Printf("警告: 解析detail.xml失败: %v", err)
		}
	}

	// 解析通知书详情XML（如果存在）
	var noticeDetailData *PatentNoticeDetailXML
	if noticeDetailXMLPath != "" {
		noticeDetailData, err = p.parseNoticeDetailXML(noticeDetailXMLPath)
		if err != nil {
			log.Printf("警告: 解析通知书详情XML失败: %v", err)
		}
	}

	// 查找ZIP文件
	var zipFilePath string
	files, _ := ioutil.ReadDir(dirPath)
	for _, file := range files {
		if strings.HasSuffix(strings.ToLower(file.Name()), ".zip") {
			zipFilePath = filepath.Join(dirPath, file.Name())
			break
		}
	}

	// 查找签名文件
	var signatureFilePath string
	signatureDir := filepath.Join(dirPath, "QIANMINGWJ")
	if _, err := os.Stat(signatureDir); err == nil {
		signatureFiles, _ := ioutil.ReadDir(signatureDir)
		for _, file := range signatureFiles {
			if strings.HasSuffix(strings.ToLower(file.Name()), ".txt") {
				signatureFilePath = filepath.Join(signatureDir, file.Name())
				break
			}
		}
	}

	// 转换相对路径
	relativeDir := strings.TrimPrefix(dirPath, "./")
	relativeListXML := filepath.Join(relativeDir, "list.xml")
	relativeDetailXML := ""
	if detailXMLPath != "" {
		relativeDetailXML = strings.TrimPrefix(detailXMLPath, "./")
	}
	relativeZipFile := ""
	if zipFilePath != "" {
		relativeZipFile = strings.TrimPrefix(zipFilePath, "./")
	}
	relativeSignatureFile := ""
	if signatureFilePath != "" {
		relativeSignatureFile = strings.TrimPrefix(signatureFilePath, "./")
	}

	// 确定使用的详情XML路径
	usedDetailXMLPath := ""
	if noticeDetailXMLPath != "" {
		// 计算相对路径
		if strings.HasPrefix(noticeDetailXMLPath, "./") {
			usedDetailXMLPath = strings.TrimPrefix(noticeDetailXMLPath, "./")
		} else {
			usedDetailXMLPath = noticeDetailXMLPath
		}
	} else if relativeDetailXML != "" {
		usedDetailXMLPath = relativeDetailXML
	}

	// 扫描TIF文件
	tifFiles := p.scanTifFiles(dirPath)

	// 保存到数据库
	err = p.saveToDatabase(listData, detailData, noticeDetailData, relativeListXML, usedDetailXMLPath, relativeZipFile, relativeSignatureFile, tifFiles)
	if err != nil {
		return fmt.Errorf("保存数据库失败: %v", err)
	}

	return nil
}

// scanTifFiles 扫描目录中的所有TIF文件
func (p *PatentParser) scanTifFiles(dirPath string) []string {
	var tifFiles []string

	// 递归扫描目录
	filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略错误，继续扫描
		}

		if !info.IsDir() {
			ext := strings.ToLower(filepath.Ext(info.Name()))
			if ext == ".tif" || ext == ".tiff" {
				// 保存相对路径
				relativePath := strings.TrimPrefix(path, "./")
				tifFiles = append(tifFiles, relativePath)
			}
		}

		return nil
	})

	return tifFiles
}

// parseListXML 解析list.xml文件
func (p *PatentParser) parseListXML(filePath string) (*PatentListXML, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	// 检查是否是GBK编码，如果是则转换为UTF-8
	dataStr := string(data)
	if strings.Contains(dataStr[:100], "encoding=\"GBK\"") || strings.Contains(dataStr[:100], "encoding=\"gbk\"") {
		// 先转换编码
		decoder := simplifiedchinese.GBK.NewDecoder()
		reader := transform.NewReader(strings.NewReader(dataStr), decoder)
		utf8Data, err := ioutil.ReadAll(reader)
		if err != nil {
			return nil, fmt.Errorf("GBK编码转换失败: %v", err)
		}
		// 替换编码声明
		dataStr = string(utf8Data)
		dataStr = strings.Replace(dataStr, "encoding=\"GBK\"", "encoding=\"UTF-8\"", 1)
		dataStr = strings.Replace(dataStr, "encoding=\"gbk\"", "encoding=\"UTF-8\"", 1)
		data = []byte(dataStr)
	}

	var listXML PatentListXML
	err = xml.Unmarshal(data, &listXML)
	if err != nil {
		return nil, err
	}

	return &listXML, nil
}

// parseDetailXML 解析detail.xml文件
func (p *PatentParser) parseDetailXML(filePath string) (*PatentDetailXML, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	// 检查是否是GBK编码，如果是则转换为UTF-8
	dataStr := string(data)
	if strings.Contains(dataStr[:100], "encoding=\"GBK\"") || strings.Contains(dataStr[:100], "encoding=\"gbk\"") {
		// 先转换编码
		decoder := simplifiedchinese.GBK.NewDecoder()
		reader := transform.NewReader(strings.NewReader(dataStr), decoder)
		utf8Data, err := ioutil.ReadAll(reader)
		if err != nil {
			return nil, fmt.Errorf("GBK编码转换失败: %v", err)
		}
		// 替换编码声明
		dataStr = string(utf8Data)
		dataStr = strings.Replace(dataStr, "encoding=\"GBK\"", "encoding=\"UTF-8\"", 1)
		dataStr = strings.Replace(dataStr, "encoding=\"gbk\"", "encoding=\"UTF-8\"", 1)
		data = []byte(dataStr)
	}

	var detailXML PatentDetailXML
	err = xml.Unmarshal(data, &detailXML)
	if err != nil {
		return nil, err
	}

	return &detailXML, nil
}

// parseNoticeDetailXML 解析通知书详情XML文件
func (p *PatentParser) parseNoticeDetailXML(filePath string) (*PatentNoticeDetailXML, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	// 检查是否是GBK编码，如果是则转换为UTF-8
	dataStr := string(data)
	if strings.Contains(dataStr[:100], "encoding=\"GBK\"") || strings.Contains(dataStr[:100], "encoding=\"gbk\"") {
		// 先转换编码
		decoder := simplifiedchinese.GBK.NewDecoder()
		reader := transform.NewReader(strings.NewReader(dataStr), decoder)
		utf8Data, err := ioutil.ReadAll(reader)
		if err != nil {
			return nil, fmt.Errorf("GBK编码转换失败: %v", err)
		}
		// 替换编码声明
		dataStr = string(utf8Data)
		dataStr = strings.Replace(dataStr, "encoding=\"GBK\"", "encoding=\"UTF-8\"", 1)
		dataStr = strings.Replace(dataStr, "encoding=\"gbk\"", "encoding=\"UTF-8\"", 1)
		data = []byte(dataStr)
	}

	var noticeDetailXML PatentNoticeDetailXML
	err = xml.Unmarshal(data, &noticeDetailXML)
	if err != nil {
		return nil, err
	}

	return &noticeDetailXML, nil
}

// saveToDatabase 保存数据到数据库 - 简化版本
func (p *PatentParser) saveToDatabase(listData *PatentListXML, detailData *PatentDetailXML, noticeDetailData *PatentNoticeDetailXML, listXMLPath, detailXMLPath, zipFilePath, signatureFilePath string, tifFiles []string) error {
	now := time.Now()

	// 解析发文日期
	var fawenrq *time.Time
	if listData.TongzhiInfo.Shuxingxx.Fawenr != "" {
		if parsedTime, err := time.Parse("20060102", listData.TongzhiInfo.Shuxingxx.Fawenr); err == nil {
			fawenrq = &parsedTime
		}
	}

	// 解析申请日期
	var shenqingr *time.Time
	if listData.TongzhiInfo.Shuxingxx.Shenqingr != "" {
		if parsedTime, err := time.Parse("20060102", listData.TongzhiInfo.Shuxingxx.Shenqingr); err == nil {
			shenqingr = &parsedTime
		}
	}

	// 解析缴费截止日期 (pay_deadline_date) 并保存到 DAFURQ 字段
	var dafurq *time.Time
	if detailXMLPath != "" {
		if payDeadlineDate := p.extractPayDeadlineDate(detailXMLPath); payDeadlineDate != nil {
			dafurq = payDeadlineDate
			log.Printf("✅ 成功解析缴费截止日期: %s -> DAFURQ: %s",
				listData.TongzhiInfo.Shuxingxx.Tongzhisbm,
				dafurq.Format("2006-01-02"))
		}
	}

	// 计算费用提醒日期（基于答复日期）
	var feeReminderDate *time.Time
	var feeReminderType string
	if dafurq != nil && listData.TongzhiInfo.Shuxingxx.Tongzhismc != "" {
		// 只处理专利证书类型
		tempNotice := &model.PatentNotice{
			TONGZHISMC:  listData.TongzhiInfo.Shuxingxx.Tongzhismc,
			SHENQINGR:   shenqingr,
			QIANZHANGBJ: listData.Qianzhangbj,
		}
		if p.isPatentCertificate(tempNotice) {
			feeReminderDate = p.calculatePatentCertificateReminder(*shenqingr)
			feeReminderType = listData.TongzhiInfo.Shuxingxx.Tongzhismc
		}
	} else if shenqingr != nil && listData.TongzhiInfo.Shuxingxx.Tongzhismc != "" {
		// 只处理专利证书类型
		tempNotice := &model.PatentNotice{
			TONGZHISMC:  listData.TongzhiInfo.Shuxingxx.Tongzhismc,
			SHENQINGR:   shenqingr,
			QIANZHANGBJ: listData.Qianzhangbj,
		}
		if p.isPatentCertificate(tempNotice) {
			feeReminderDate = p.calculatePatentCertificateReminder(*shenqingr)
			feeReminderType = listData.TongzhiInfo.Shuxingxx.Tongzhismc
		}
	}

	// 创建通知书记录
	notice := &model.PatentNotice{
		TONGZHISBH:        listData.TongzhiInfo.Shuxingxx.Tongzhisbm,
		TONGZHISID:        listData.Tongzhisid,
		TONGZHISDM:        listData.TongzhiInfo.Shuxingxx.Tongzhisbm,
		TONGZHISMC:        listData.TongzhiInfo.Shuxingxx.Tongzhismc,
		FAMINGMC:          listData.TongzhiInfo.Shuxingxx.Famingmc,
		FAWENXLH:          listData.Fawenxlh,
		SHENQINGBH:        listData.TongzhiInfo.Shuxingxx.Shenqingh,
		SHENQINGR:         shenqingr,
		FAWENRQ:           fawenrq,
		DAFURQ:            dafurq, // 保存缴费截止日期到答复日期字段
		ReminderDate:      feeReminderDate,
		ReminderType:      feeReminderType,
		QIANMINGXX:        listData.TongzhiInfo.Qianmingxx.Qianmingxx,
		XIAZAIRQ:          now.Format("20060102"),
		XIAZAICS:          "1",
		ZHUANGTAI:         "待处理",
		SHIFOUSC:          "0",
		DaoChuZT:          "pending",
		NEIBUBH:           listData.TongzhiInfo.Shuxingxx.Neibubh,
		ShouCiNFND:        listData.TongzhiInfo.Shuxingxx.ShoucinfoNd,
		QIANZHANGBJ:       listData.Qianzhangbj,
		ListXMLPath:       listXMLPath,
		DetailXMLPath:     detailXMLPath,
		ZipFilePath:       zipFilePath,
		SignatureFilePath: signatureFilePath,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// 如果是专利，自动设置提醒类型和提醒日期
	if p.isPatentNotice(notice) {
		// 设置提醒类型
		notice.ReminderType = "缴费"
		// 计算提醒日期（如申请日+1个月-提前天数，这里假设提前15天）
		if notice.SHENQINGR != nil {
			reminderDays := 15
			reminderDate := notice.SHENQINGR.AddDate(0, 1, -reminderDays)
			notice.ReminderDate = &reminderDate
		}
	}

	// 处理通知书记录
	if err := p.handleNoticeUpsert(notice); err != nil {
		return fmt.Errorf("保存通知书失败: %v", err)
	}
	p.stats.TotalNotices++

	// 保存通知书详细信息
	if noticeDetailData != nil {
		if err := p.saveNoticeDetailWithID(noticeDetailData, listData.TongzhiInfo.Shuxingxx.Tongzhisbm, listData.Tongzhisid, detailXMLPath); err != nil {
			log.Printf("⚠️  保存通知书详细信息失败 (通知书编号: %s): %v", listData.TongzhiInfo.Shuxingxx.Tongzhisbm, err)
		} else {
			p.stats.TotalDetails++
			log.Printf("✅ 成功保存通知书详细信息: %s", listData.TongzhiInfo.Shuxingxx.Tongzhisbm)
		}
	}

	// 扫描并保存附件
	if err := p.scanAndSaveAttachments(listData.Tongzhisid, listData.TongzhiInfo.Shuxingxx.Tongzhisbm); err != nil {
		log.Printf("⚠️  附件扫描失败 (通知书ID: %s): %v", listData.Tongzhisid, err)
	}

	// 自动创建费用计划（如果是专利相关通知书）
	if err := p.createFeeScheduleIfPatent(notice); err != nil {
		log.Printf("⚠️ 创建费用计划失败: %v", err)
		// 不影响主流程，只记录错误
	}

	// 更新通知书的距离缴费日天数
	if err := p.updateNoticeNextFeeDueDays(notice); err != nil {
		log.Printf("⚠️ 更新通知书缴费日天数失败: %v", err)
		// 不影响主流程，只记录错误
	}

	// 生成统一提醒
	if err := p.generateUnifiedReminders(notice); err != nil {
		log.Printf("⚠️ 生成统一提醒失败: %v", err)
		// 不影响主流程，只记录错误
	}

	return nil
}

// extractPayDeadlineDate 从通知书详情XML中提取缴费截止日期
func (p *PatentParser) extractPayDeadlineDate(detailXMLPath string) *time.Time {
	if detailXMLPath == "" {
		return nil
	}

	// 读取XML文件内容
	data, err := ioutil.ReadFile(detailXMLPath)
	if err != nil {
		log.Printf("⚠️  读取详情XML文件失败: %v", err)
		return nil
	}

	// 检查是否是GBK编码，如果是则转换为UTF-8
	dataStr := string(data)
	if strings.Contains(dataStr[:100], "encoding=\"GBK\"") || strings.Contains(dataStr[:100], "encoding=\"gbk\"") {
		// 先转换编码
		decoder := simplifiedchinese.GBK.NewDecoder()
		reader := transform.NewReader(strings.NewReader(dataStr), decoder)
		utf8Data, err := ioutil.ReadAll(reader)
		if err != nil {
			log.Printf("⚠️  GBK编码转换失败: %v", err)
			return nil
		}
		// 替换编码声明
		dataStr = string(utf8Data)
		dataStr = strings.Replace(dataStr, "encoding=\"GBK\"", "encoding=\"UTF-8\"", 1)
		dataStr = strings.Replace(dataStr, "encoding=\"gbk\"", "encoding=\"UTF-8\"", 1)
	}

	// 使用正则表达式或字符串搜索提取 pay_deadline_date 字段
	if strings.Contains(dataStr, "<pay_deadline_date") {
		start := strings.Index(dataStr, "<pay_deadline_date")
		if start != -1 {
			end := strings.Index(dataStr[start:], "</pay_deadline_date>")
			if end != -1 {
				// 提取标签内容
				section := dataStr[start : start+end]
				if tagStart := strings.Index(section, ">"); tagStart != -1 {
					dateStr := strings.TrimSpace(section[tagStart+1:])

					// 尝试解析日期，支持多种格式
					dateFormats := []string{
						"20060102",   // 20181231
						"2006-01-02", // 2018-12-31
						"2006/01/02", // 2018/12/31
						"2006.01.02", // 2018.12.31
					}

					for _, format := range dateFormats {
						if parsedTime, err := time.Parse(format, dateStr); err == nil {
							log.Printf("🎯 成功解析缴费截止日期: %s -> %s", dateStr, parsedTime.Format("2006-01-02"))
							return &parsedTime
						}
					}

					log.Printf("⚠️  无法解析缴费截止日期格式: %s", dateStr)
				}
			}
		}
	}

	return nil
}

// saveNoticeDetail 保存通知书详细信息到notice_details表
func (p *PatentParser) saveNoticeDetail(noticeDetailData *PatentNoticeDetailXML, tongzhisbh, xmlFilePath string) error {
	return nil
}

// saveNoticeDetailWithID 保存通知书详细信息到notice_details表 - 使用tongzhisid作为唯一标识
func (p *PatentParser) saveNoticeDetailWithID(noticeDetailData *PatentNoticeDetailXML, tongzhisbh, tongzhisid, xmlFilePath string) error {
	now := time.Now()

	// 将申请人信息转换为JSON字符串
	var applicantInfoJSON string
	if len(noticeDetailData.ApplicantInfo.ApplicantNames) > 0 {
		applicantInfoData := make([]map[string]interface{}, 0)
		for _, applicant := range noticeDetailData.ApplicantInfo.ApplicantNames {
			applicantInfoData = append(applicantInfoData, map[string]interface{}{
				"name": applicant.Name,
				"seq":  applicant.Seq,
			})
		}
		if jsonBytes, err := json.Marshal(applicantInfoData); err == nil {
			applicantInfoJSON = string(jsonBytes)
		}
	}

	// 将代理机构信息转换为JSON字符串
	var patentAgencyInfoJSON string
	if noticeDetailData.PatentAgency.AgencyName != "" || len(noticeDetailData.PatentAgency.AgentInfos) > 0 {
		patentAgencyData := map[string]interface{}{
			"agency_name": noticeDetailData.PatentAgency.AgencyName,
			"agency_code": noticeDetailData.PatentAgency.AgencyCode,
			"agents":      make([]map[string]interface{}, 0),
		}

		for _, agent := range noticeDetailData.PatentAgency.AgentInfos {
			patentAgencyData["agents"] = append(patentAgencyData["agents"].([]map[string]interface{}), map[string]interface{}{
				"agent_name":   agent.AgentName,
				"agent_workid": agent.AgentWorkid,
				"agent_phone":  agent.AgentPhone,
				"seq":          agent.Seq,
			})
		}

		if jsonBytes, err := json.Marshal(patentAgencyData); err == nil {
			patentAgencyInfoJSON = string(jsonBytes)
		}
	}

	// 创建通知书详细信息记录
	noticeDetail := &model.NoticeDetail{
		TONGZHISBH:        tongzhisbh,
		NoticeName:        noticeDetailData.NoticeName,
		ApplicationNumber: noticeDetailData.ApplicationNumber,
		InventionTitle:    noticeDetailData.InventionTitle,
		NoticeSentSerial:  noticeDetailData.NoticeInfo.NoticeSentSerial,
		NoticeSentDate:    noticeDetailData.NoticeInfo.NoticeSentDate,
		NoticeSentType:    noticeDetailData.NoticeInfo.NoticeSentType,
		ApplicantInfo:     applicantInfoJSON,
		PatentAgencyInfo:  patentAgencyInfoJSON,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// 检查是否已存在该通知书的详细信息 - 使用通知书编号和发文序列号的组合作为唯一标识
	var existingDetail model.NoticeDetail
	result := p.db.Where("tongzhisbh = ? AND notice_sent_serial = ?", tongzhisbh, noticeDetailData.NoticeInfo.NoticeSentSerial).First(&existingDetail)

	if result.Error == nil {
		// 更新现有记录
		noticeDetail.ID = existingDetail.ID
		noticeDetail.CreatedAt = existingDetail.CreatedAt
		if err := p.db.Save(noticeDetail).Error; err != nil {
			return fmt.Errorf("更新通知书详细信息失败: %v", err)
		}
		log.Printf("🔄 更新通知书详细信息: %s (ID: %s)", tongzhisbh, tongzhisid)
	} else if result.Error == gorm.ErrRecordNotFound {
		// 插入新记录
		if err := p.db.Create(noticeDetail).Error; err != nil {
			return fmt.Errorf("插入通知书详细信息失败: %v", err)
		}
		log.Printf("🆕 插入通知书详细信息: %s (ID: %s)", tongzhisbh, tongzhisid)
	} else {
		return fmt.Errorf("查询现有通知书详细信息失败: %v", result.Error)
	}

	// 保存代理人信息到patent_agents表
	if err := p.savePatentAgents(noticeDetailData, tongzhisbh); err != nil {
		log.Printf("⚠️  保存代理人信息失败: %v", err)
	}

	// 保存客户信息到patent_customers表
	if err := p.saveCustomersFromNoticeDetail(noticeDetailData, tongzhisbh); err != nil {
		log.Printf("⚠️  保存客户信息失败: %v", err)
	}

	return nil
}

// savePatentAgents 保存代理人信息到patent_agents表
func (p *PatentParser) savePatentAgents(noticeDetailData *PatentNoticeDetailXML, tongzhisbh string) error {
	log.Printf("🔍 检查代理人信息 - 通知书编号: %s", tongzhisbh)
	log.Printf("   代理机构名称: '%s'", noticeDetailData.PatentAgency.AgencyName)
	log.Printf("   代理机构代码: '%s'", noticeDetailData.PatentAgency.AgencyCode)
	log.Printf("   代理人信息数量: %d", len(noticeDetailData.PatentAgency.AgentInfos))

	// 先检查是否有有效的代理人信息
	hasValidAgent := false
	for i, agentInfo := range noticeDetailData.PatentAgency.AgentInfos {
		log.Printf("   代理人%d: 姓名='%s', 工作证='%s', 电话='%s'", i+1, agentInfo.AgentName, agentInfo.AgentWorkid, agentInfo.AgentPhone)
		if strings.TrimSpace(agentInfo.AgentName) != "" {
			hasValidAgent = true
		}
	}

	// 如果代理机构名称和代理人都是空的，跳过
	if strings.TrimSpace(noticeDetailData.PatentAgency.AgencyName) == "" && !hasValidAgent {
		log.Printf("⏭️  跳过：无有效代理人信息")
		return nil
	}

	now := time.Now()
	agentsSaved := 0

	// 处理代理机构中的每个代理人
	for _, agentInfo := range noticeDetailData.PatentAgency.AgentInfos {
		agentName := strings.TrimSpace(agentInfo.AgentName)
		if agentName == "" {
			continue
		}

		// 检查代理人是否已存在
		var existingAgent model.PatentAgent
		agencyName := strings.TrimSpace(noticeDetailData.PatentAgency.AgencyName)
		result := p.db.Where("agent_name = ? AND agency_name = ?", agentName, agencyName).First(&existingAgent)

		agent := &model.PatentAgent{
			AgentName:  agentName,
			AgentCode:  strings.TrimSpace(agentInfo.AgentWorkid),
			AgencyName: agencyName,
			CreatedAt:  now,
			UpdatedAt:  now,
		}

		if result.Error == gorm.ErrRecordNotFound {
			// 插入新代理人
			if err := p.db.Create(agent).Error; err != nil {
				log.Printf("⚠️  插入代理人失败: %v", err)
				continue
			}
			log.Printf("🆕 插入代理人: %s (%s)", agentName, agencyName)
			agentsSaved++
		} else {
			log.Printf("⏭️  代理人已存在: %s (%s)", agentName, agencyName)
		}
	}

	log.Printf("✅ 成功保存 %d 个代理人", agentsSaved)
	return nil
}

// saveCustomersFromNoticeDetail 从通知书详情中保存客户信息
func (p *PatentParser) saveCustomersFromNoticeDetail(noticeDetailData *PatentNoticeDetailXML, tongzhisbh string) error {
	log.Printf("🔍 检查客户信息 - 通知书编号: %s", tongzhisbh)

	now := time.Now()
	customersSaved := 0

	// 保存申请人信息作为客户
	for i, applicant := range noticeDetailData.ApplicantInfo.ApplicantNames {
		applicantName := strings.TrimSpace(applicant.Name)
		if applicantName == "" {
			continue
		}

		log.Printf("   申请人%d: '%s'", i+1, applicantName)

		// 检查客户是否已存在
		var existingCustomer model.PatentCustomer
		result := p.db.Where("customer_name = ? AND customer_type = ?", applicantName, "申请人").First(&existingCustomer)

		customer := &model.PatentCustomer{
			CustomerName: applicantName,
			CustomerType: "申请人",
			ContactInfo:  "{}",
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		if result.Error == gorm.ErrRecordNotFound {
			// 插入新客户
			if err := p.db.Create(customer).Error; err != nil {
				log.Printf("⚠️  插入申请人客户失败: %v", err)
				continue
			}
			log.Printf("🆕 插入申请人客户: %s", applicantName)
			customersSaved++
		} else {
			log.Printf("⏭️  申请人客户已存在: %s", applicantName)
		}
	}

	// 保存代理机构信息作为客户
	agencyName := strings.TrimSpace(noticeDetailData.PatentAgency.AgencyName)
	if agencyName != "" {
		log.Printf("   代理机构: '%s'", agencyName)

		// 检查代理机构客户是否已存在
		var existingAgencyCustomer model.PatentCustomer
		result := p.db.Where("customer_name = ? AND customer_type = ?", agencyName, "代理机构").First(&existingAgencyCustomer)

		agencyCustomer := &model.PatentCustomer{
			CustomerName: agencyName,
			CustomerType: "代理机构",
			ContactInfo:  "{}",
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		if result.Error == gorm.ErrRecordNotFound {
			// 插入新代理机构客户
			if err := p.db.Create(agencyCustomer).Error; err != nil {
				log.Printf("⚠️  插入代理机构客户失败: %v", err)
			} else {
				log.Printf("🆕 插入代理机构客户: %s", agencyName)
				customersSaved++
			}
		} else {
			log.Printf("⏭️  代理机构客户已存在: %s", agencyName)
		}
	}

	log.Printf("✅ 成功保存 %d 个客户", customersSaved)
	return nil
}

// handleNoticeUpsert 处理通知书的插入或更新逻辑
func (p *PatentParser) handleNoticeUpsert(notice *model.PatentNotice) error {
	var existingNotice model.PatentNotice
	// 使用通知书ID作为唯一标识，因为每个通知书ID都是唯一的
	result := p.db.Where("tongzhisid = ?", notice.TONGZHISID).First(&existingNotice)

	if result.Error == nil {
		// 找到了相同ID的记录，执行更新操作
		return p.updateExistingNotice(notice, &existingNotice)
	} else if result.Error == gorm.ErrRecordNotFound {
		// 没有找到相同ID的记录，执行插入操作
		return p.insertNewNotice(notice)
	} else {
		// 数据库查询出错
		return fmt.Errorf("查询现有通知书失败: %v", result.Error)
	}
}

// updateExistingNotice 更新现有通知书记录
func (p *PatentParser) updateExistingNotice(newNotice *model.PatentNotice, existingNotice *model.PatentNotice) error {
	log.Printf("🔄 业务逻辑：更新现有记录")
	log.Printf("   通知书编号: %s", newNotice.TONGZHISBH)
	log.Printf("   通知书名称: %s", newNotice.TONGZHISMC)
	log.Printf("   现有记录ID: %d", existingNotice.ID)

	// 保持原有的ID和创建时间，更新其他字段
	newNotice.ID = existingNotice.ID
	newNotice.CreatedAt = existingNotice.CreatedAt
	newNotice.UpdatedAt = time.Now()

	// 执行更新操作
	if err := p.db.Save(newNotice).Error; err != nil {
		return fmt.Errorf("更新通知书记录失败: %v", err)
	}

	log.Printf("✅ 成功更新通知书记录 ID: %d", newNotice.ID)
	return nil
}

// insertNewNotice 插入新的通知书记录
func (p *PatentParser) insertNewNotice(notice *model.PatentNotice) error {
	// 检查是否存在相同编号但不同类型的记录
	var sameNumberNotices []model.PatentNotice
	if err := p.db.Where("tongzhisbh = ?", notice.TONGZHISBH).Find(&sameNumberNotices).Error; err != nil {
		return fmt.Errorf("查询同编号通知书失败: %v", err)
	}

	if len(sameNumberNotices) > 0 {
		log.Printf("🆕 业务逻辑：相同编号不同类型，添加新记录")
		log.Printf("   通知书编号: %s", notice.TONGZHISBH)
		log.Printf("   新类型: %s", notice.TONGZHISMC)
		log.Printf("   已存在 %d 条同编号记录", len(sameNumberNotices))
	} else {
		log.Printf("🆕 业务逻辑：全新通知书，添加新记录")
		log.Printf("   通知书编号: %s", notice.TONGZHISBH)
		log.Printf("   通知书名称: %s", notice.TONGZHISMC)
	}

	// 执行插入操作
	if err := p.db.Create(notice).Error; err != nil {
		return fmt.Errorf("插入通知书记录失败: %v", err)
	}

	log.Printf("✅ 成功插入通知书记录 ID: %d", notice.ID)

	// 自动创建缴费提醒记录（如果有申请日期且费用提醒日期在1年内）
	if err := p.createFeeReminderIfNeeded(notice); err != nil {
		log.Printf("⚠️ 创建缴费提醒记录失败: %v", err)
		// 不影响主流程，只记录错误
	}

	// 自动创建费用计划（如果是专利相关通知书）
	if err := p.createFeeScheduleIfPatent(notice); err != nil {
		log.Printf("⚠️ 创建费用计划失败: %v", err)
		// 不影响主流程，只记录错误
	}

	// 更新通知书的距离缴费日天数
	if err := p.updateNoticeNextFeeDueDays(notice); err != nil {
		log.Printf("⚠️ 更新通知书缴费日天数失败: %v", err)
		// 不影响主流程，只记录错误
	}

	return nil
}

// scanAndSaveAttachments 根据已知规律直接验证附件文件
func (p *PatentParser) scanAndSaveAttachments(tongzhisid, tongzhisbh string) error {
	log.Printf("🔍 开始验证附件 - 通知书ID: %s, 编号: %s", tongzhisid, tongzhisbh)

	baseDir := "uploads/extracted"
	var pdfFiles, tifFiles []string

	// 只扫描最新的时间戳目录，避免重复处理相同文件
	timestampDirs, err := filepath.Glob(filepath.Join(baseDir, "*"))
	if err != nil {
		log.Printf("扫描时间戳目录失败: %v", err)
		return nil
	}

	// 按时间戳排序，取最新的目录
	sort.Strings(timestampDirs)
	if len(timestampDirs) == 0 {
		log.Printf("没有找到时间戳目录")
		return nil
	}

	// 只处理最新的时间戳目录
	latestTimestampDir := timestampDirs[len(timestampDirs)-1]
	log.Printf("📁 使用最新时间戳目录: %s", latestTimestampDir)

	timestampDirs = []string{latestTimestampDir} // 只保留最新目录

	for _, timestampDir := range timestampDirs {
		if info, err := os.Stat(timestampDir); err == nil && info.IsDir() {
			// 1. 验证TIF文件 - 规律: timestamp/GA000174073871/GA000174073871/GA000174073871/000001.tif
			tifBasePath := filepath.Join(timestampDir, tongzhisid, tongzhisid, tongzhisid)
			if _, err := os.Stat(tifBasePath); err == nil {
				// 检查常见的TIF文件名
				tifFileNames := []string{"000001.tif", "000002.tif", "000003.tif", "000004.tif", "000005.tif"}
				for _, fileName := range tifFileNames {
					tifPath := filepath.Join(tifBasePath, fileName)
					if _, err := os.Stat(tifPath); err == nil {
						log.Printf("✅ 找到TIF文件: %s", tifPath)
						tifFiles = append(tifFiles, tifPath)
					}
				}
			}

			// 2. 验证PDF文件 - 规律: timestamp/1465214RM56E4B93CA/1465214RM56E4B93/1465214RM56E4B93/1465214RM56E4B93.pdf
			// 尝试不同的CA后缀组合
			possibleCASuffixes := []string{"CA", "CB", "CC", "CD", "CE"}
			for _, suffix := range possibleCASuffixes {
				caDir := tongzhisid + suffix
				pdfBasePath := filepath.Join(timestampDir, caDir, tongzhisid, tongzhisid)
				pdfFilePath := filepath.Join(pdfBasePath, tongzhisid+".pdf")

				if _, err := os.Stat(pdfFilePath); err == nil {
					log.Printf("✅ 找到PDF文件: %s", pdfFilePath)
					pdfFiles = append(pdfFiles, pdfFilePath)
				}
			}
		}
	}

	log.Printf("📊 验证结果 - PDF文件: %d, TIF文件: %d", len(pdfFiles), len(tifFiles))

	// 保存附件记录到数据库
	attachmentCount := 0

	// 保存TIF文件
	for i, tifPath := range tifFiles {
		// 生成唯一的附件编号：通知书ID + TIF + 索引（保持与原格式一致）
		uniqueFujianbh := fmt.Sprintf("%s_TIF_%d", tongzhisid, i+1)

		// 检查是否已存在相同的附件
		var existingAttachment model.PatentAttachment
		result := p.db.Where("fujianbh = ?", uniqueFujianbh).First(&existingAttachment)

		attachment := &model.PatentAttachment{
			FUJIANBH:     uniqueFujianbh, // 使用更唯一的附件编号
			TONGZHISID:   tongzhisid,     // 使用TONGZHISID作为主要关联键
			TONGZHISBH:   tongzhisbh,     // 保留编号用于显示
			WENJIANLX:    "IMAGE",
			FUJIANLX:     ".tif",
			FUJIANMC:     fmt.Sprintf("通知书图片%d", i+1),
			WENJIANBH:    filepath.Base(tifPath),
			FilePath:     tifPath,
			RelativePath: strings.TrimPrefix(tifPath, "uploads/extracted/"),
			FileExists:   true,
			FUJIANDX:     fmt.Sprintf("%d", p.getFileSize(tifPath)),
			UpdatedAt:    time.Now(),
		}

		if result.Error == nil {
			// 附件已存在，更新记录
			log.Printf("🔄 TIF附件已存在，更新: %s", uniqueFujianbh)
			attachment.ID = existingAttachment.ID
			attachment.CreatedAt = existingAttachment.CreatedAt
			if err := p.db.Save(attachment).Error; err != nil {
				log.Printf("更新TIF附件失败: %v", err)
			} else {
				log.Printf("✅ 成功更新TIF附件: %s", uniqueFujianbh)
				attachmentCount++
			}
		} else {
			// 附件不存在，创建新记录
			log.Printf("🆕 创建新TIF附件: %s", uniqueFujianbh)
			attachment.CreatedAt = time.Now()
			if err := p.db.Create(attachment).Error; err != nil {
				log.Printf("创建TIF附件失败: %v", err)
			} else {
				log.Printf("✅ 成功创建TIF附件: %s", uniqueFujianbh)
				attachmentCount++
			}
		}
	}

	// 保存PDF文件
	for i, pdfPath := range pdfFiles {
		// 生成唯一的附件编号：通知书ID + PDF + 索引（保持与原格式一致）
		uniqueFujianbh := fmt.Sprintf("%s_PDF_%d", tongzhisid, i+1)

		// 检查是否已存在相同的附件
		var existingAttachment model.PatentAttachment
		result := p.db.Where("fujianbh = ?", uniqueFujianbh).First(&existingAttachment)

		attachment := &model.PatentAttachment{
			FUJIANBH:     uniqueFujianbh, // 使用更唯一的附件编号
			TONGZHISID:   tongzhisid,     // 使用TONGZHISID作为主要关联键
			TONGZHISBH:   tongzhisbh,     // 保留编号用于显示
			WENJIANLX:    "DOCUMENT",
			FUJIANLX:     ".pdf",
			FUJIANMC:     fmt.Sprintf("专利证书%d", i+1),
			WENJIANBH:    filepath.Base(pdfPath),
			FilePath:     pdfPath,
			RelativePath: strings.TrimPrefix(pdfPath, "uploads/extracted/"),
			FileExists:   true,
			FUJIANDX:     fmt.Sprintf("%d", p.getFileSize(pdfPath)),
			UpdatedAt:    time.Now(),
		}

		if result.Error == nil {
			// 附件已存在，更新记录
			log.Printf("🔄 PDF附件已存在，更新: %s", uniqueFujianbh)
			attachment.ID = existingAttachment.ID
			attachment.CreatedAt = existingAttachment.CreatedAt
			if err := p.db.Save(attachment).Error; err != nil {
				log.Printf("更新PDF附件失败: %v", err)
			} else {
				log.Printf("✅ 成功更新PDF附件: %s", uniqueFujianbh)
				attachmentCount++
			}
		} else {
			// 附件不存在，创建新记录
			log.Printf("🆕 创建新PDF附件: %s", uniqueFujianbh)
			attachment.CreatedAt = time.Now()
			if err := p.db.Create(attachment).Error; err != nil {
				log.Printf("创建PDF附件失败: %v", err)
			} else {
				log.Printf("✅ 成功创建PDF附件: %s", uniqueFujianbh)
				attachmentCount++
			}
		}
	}

	if attachmentCount > 0 {
		log.Printf("✅ 成功保存 %d 个附件 (通知书: %s)", attachmentCount, tongzhisbh)
		p.stats.TotalAttachments += attachmentCount
	}

	return nil
}

// getFileSize 获取文件大小
func (p *PatentParser) getFileSize(filePath string) int64 {
	if info, err := os.Stat(filePath); err == nil {
		return info.Size()
	}
	return 0
}

// TestScanAttachments 公开的测试方法，用于测试附件扫描
func (p *PatentParser) TestScanAttachments(tongzhisid, tongzhisbh string) error {
	return p.scanAndSaveAttachments(tongzhisid, tongzhisbh)
}

// calculateFeeReminderDate 基于申请日期计算费用提醒日期
func (p *PatentParser) calculateFeeReminderDate(notice *model.PatentNotice) *time.Time {
	log.Printf("🔔 计算费用提醒日期 - 通知书类型: %s, 申请日期: %s", notice.TONGZHISMC, notice.SHENQINGR.Format("2006-01-02"))

	// 只处理专利证书类型
	if p.isPatentCertificate(notice) {
		return p.calculatePatentCertificateReminder(*notice.SHENQINGR)
	}

	// 其他通知书类型不计算费用提醒日期
	log.Printf("⏭️ 跳过非专利证书类型 - 通知书类型: %s", notice.TONGZHISMC)
	return nil
}

// isPatentCertificate 判断是否为专利证书类型
func (p *PatentParser) isPatentCertificate(notice *model.PatentNotice) bool {
	// 条件1: Qianzhangbj为1
	if notice.QIANZHANGBJ != "1" {
		return false
	}

	// 条件2: Tongzhisdm前几位为40000
	if len(notice.TONGZHISDM) < 5 {
		return false
	}

	prefix := notice.TONGZHISDM[:5]
	return prefix == "40000"
}

// calculatePatentCertificateReminder 计算专利证书缴费提醒日期
func (p *PatentParser) calculatePatentCertificateReminder(applicationDate time.Time) *time.Time {
	now := time.Now()

	// 从notice_reminder_rules表中查找专利证书的提醒规则
	var rule model.NoticeReminderRule
	err := p.db.Where("notice_type LIKE '%专利证书%' AND is_active = ?", true).
		Order("priority DESC").
		First(&rule).Error

	var reminderDays int = 30 // 默认提前30天提醒
	if err == nil {
		reminderDays = rule.BaseDays
	}

	// 计算今年的缴费截止日：申请日 + 1个月
	// 例如：申请日 2021-05-10，则每年 6月10日 为缴费截止日
	currentYear := now.Year()
	dueDate := time.Date(currentYear, applicationDate.Month()+1, applicationDate.Day(), 0, 0, 0, 0, applicationDate.Location())

	// 如果今年的缴费截止日已经过了，计算明年的
	if dueDate.Before(now) {
		dueDate = time.Date(currentYear+1, applicationDate.Month()+1, applicationDate.Day(), 0, 0, 0, 0, applicationDate.Location())
	}

	// 计算提醒日期：缴费截止日前N天
	reminderDate := dueDate.AddDate(0, 0, -reminderDays)

	log.Printf("✅ 专利证书缴费提醒计算 - 申请日期: %s, 当前时间: %s, 缴费截止日: %s, 提醒日期: %s (提前%d天)",
		applicationDate.Format("2006-01-02"), now.Format("2006-01-02"), dueDate.Format("2006-01-02"), reminderDate.Format("2006-01-02"), reminderDays)

	return &reminderDate
}

// createFeeReminderIfNeeded 如果需要，创建缴费提醒记录
func (p *PatentParser) createFeeReminderIfNeeded(notice *model.PatentNotice) error {
	// 检查是否有申请日期
	if notice.SHENQINGR == nil {
		return nil // 没有申请日期，跳过
	}

	// 检查费用提醒日期是否在1年内
	if notice.ReminderDate != nil {
		oneYearLater := time.Now().AddDate(1, 0, 0)
		if notice.ReminderDate.After(oneYearLater) {
			return nil // 提醒日期超过1年，跳过
		}
	}

	// 检查是否有提醒日期
	if notice.ReminderDate == nil {
		log.Printf("⚠️  没有提醒日期，跳过创建缴费提醒: %s", notice.SHENQINGBH)
		return nil
	}

	// 创建缴费提醒记录
	feeReminder := &model.FeeReminder{
		SHENQINGBH:   notice.SHENQINGBH,
		ReminderType: notice.ReminderType,
		ReminderDate: *notice.ReminderDate,
		IsSent:       false,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 检查是否已存在相同的提醒记录
	var existing model.FeeReminder
	result := p.db.Where("shenqingbh = ? AND reminder_type = ? AND reminder_date = ?",
		notice.SHENQINGBH, notice.ReminderType, *notice.ReminderDate).First(&existing)

	if result.Error == gorm.ErrRecordNotFound {
		// 插入新记录
		if err := p.db.Create(feeReminder).Error; err != nil {
			return fmt.Errorf("创建缴费提醒记录失败: %v", err)
		}
		log.Printf("✅ 创建缴费提醒记录: %s, 类型: %s, 日期: %s",
			notice.SHENQINGBH, notice.ReminderType, notice.ReminderDate.Format("2006-01-02"))
	}

	return nil
}

// createFeeScheduleIfPatent 如果是专利，创建费用计划
func (p *PatentParser) createFeeScheduleIfPatent(notice *model.PatentNotice) error {
	// 检查是否是专利相关通知书
	if !p.isPatentNotice(notice) {
		return nil // 不是专利通知书，跳过
	}

	// 检查是否有申请编号和申请日期
	if notice.SHENQINGBH == "" || notice.SHENQINGR == nil {
		log.Printf("⚠️  缺少申请编号或申请日期，跳过创建费用计划: %s", notice.SHENQINGBH)
		return nil
	}

	// 检查是否已存在费用计划
	var existingSchedule model.PatentFeeSchedule
	result := p.db.Where("shenqingbh = ?", notice.SHENQINGBH).First(&existingSchedule)
	if result.Error == nil {
		log.Printf("⏭️  费用计划已存在，跳过创建: %s", notice.SHENQINGBH)
		return nil
	}

	// 确定专利类型
	patentType := p.determinePatentType(notice.SHENQINGBH, notice.TONGZHISMC)

	// 计算首年度和最后年度
	firstYear, lastYear := p.calculateFeeYears(patentType)

	// 计算到期日期（专利保护期限）
	expiryDate := p.calculateExpiryDate(*notice.SHENQINGR, patentType)

	// 创建费用计划
	feeSchedule := &model.PatentFeeSchedule{
		SHENQINGBH:         notice.SHENQINGBH,
		PatentType:         model.PatentType(patentType),
		ApplicationDate:    *notice.SHENQINGR,
		FirstAnnualFeeYear: firstYear,
		LastFeeYear:        lastYear,
		ExpiryDate:         expiryDate,
		IsActive:           true,
		// 初始化时间字段，避免空指针
		FirstFeeDueDate: time.Time{},
		LastFeeDueDate:  time.Time{},
		NextFeeDueDate:  time.Time{},
		NextFeeYear:     0,
		NextFeeAmount:   0.0,
		TotalFeeAmount:  0.0,
		PaidFeeAmount:   0.0,
		PaymentStatus:   "pending",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	// 保存到数据库
	if err := p.db.Create(feeSchedule).Error; err != nil {
		return fmt.Errorf("创建费用计划失败: %v", err)
	}

	log.Printf("✅ 创建费用计划成功: %s, 类型: %s, 首年度: %d, 最后年度: %d",
		notice.SHENQINGBH, patentType, firstYear, lastYear)

	// 自动计算缴费信息
	if err := p.calculateAndUpdateFeeSchedule(feeSchedule); err != nil {
		log.Printf("⚠️  计算费用计划信息失败: %v", err)
	}

	return nil
}

// isPatentNotice 判断是否是专利相关通知书
func (p *PatentParser) isPatentNotice(notice *model.PatentNotice) bool {
	// 检查前章标记
	if notice.QIANZHANGBJ != "1" {
		return false
	}

	// 根据通知书代码判断
	patentTypeByCode := p.getPatentTypeByTongzhisdm(notice.TONGZHISDM)
	if patentTypeByCode != "未知" {
		return true
	}

	// 根据申请编号判断
	if notice.SHENQINGBH != "" {
		patentTypeByNumber := p.getPatentTypeByApplicationNumber(notice.SHENQINGBH)
		if patentTypeByNumber != "未知" {
			return true
		}
	}

	return false
}

// getPatentTypeByTongzhisdm 根据通知书代码判断专利类型
func (p *PatentParser) getPatentTypeByTongzhisdm(tongzhisdm string) string {
	if len(tongzhisdm) < 6 {
		return "未知"
	}

	// 检查前5位是否为40000
	if tongzhisdm[:5] != "40000" {
		return "未知"
	}

	// 根据第6位判断具体类型
	if len(tongzhisdm) >= 6 {
		sixthDigit := tongzhisdm[5:6]
		switch sixthDigit {
		case "1":
			return "发明专利证书"
		case "2":
			return "实用新型专利证书"
		case "3":
			return "外观设计专利证书"
		default:
			return "未知"
		}
	}

	return "未知"
}

// getPatentTypeByApplicationNumber 根据申请编号第5位判断专利类型
func (p *PatentParser) getPatentTypeByApplicationNumber(applicationNumber string) string {
	if len(applicationNumber) < 5 {
		return "未知"
	}

	fifthDigit := applicationNumber[4:5]
	switch fifthDigit {
	case "1":
		return "发明专利证书"
	case "2":
		return "实用新型专利证书"
	case "3":
		return "外观设计专利证书"
	default:
		return "未知"
	}
}

// determinePatentType 确定专利类型
func (p *PatentParser) determinePatentType(applicationNumber, noticeName string) string {
	// 从申请号判断专利类型
	if len(applicationNumber) >= 12 {
		// 申请号格式：年份 + 类型代码 + 流水号
		// 例如：2021 2 31435217
		// 其中第5位是类型代码：1-发明，2-实用新型，3-外观设计
		if len(applicationNumber) >= 5 {
			typeCode := applicationNumber[4:5]
			switch typeCode {
			case "1":
				return "发明专利"
			case "2":
				return "实用新型专利"
			case "3":
				return "外观设计专利"
			}
		}
	}

	// 从通知书名称判断
	noticeNameLower := strings.ToLower(noticeName)
	if strings.Contains(noticeNameLower, "发明") {
		return "发明专利"
	} else if strings.Contains(noticeNameLower, "实用新型") {
		return "实用新型专利"
	} else if strings.Contains(noticeNameLower, "外观设计") {
		return "外观设计专利"
	}

	// 默认返回发明专利
	return "发明专利"
}

// calculateFeeYears 计算缴费年度
func (p *PatentParser) calculateFeeYears(patentType string) (firstYear, lastYear int) {
	switch patentType {
	case "发明专利":
		return 1, 20 // 发明专利保护期20年
	case "实用新型专利":
		return 1, 10 // 实用新型专利保护期10年
	case "外观设计专利":
		return 1, 15 // 外观设计专利保护期15年
	default:
		return 1, 20 // 默认发明专利
	}
}

// calculateExpiryDate 计算专利到期日期
func (p *PatentParser) calculateExpiryDate(applicationDate time.Time, patentType string) time.Time {
	var years int
	switch patentType {
	case "发明专利":
		years = 20
	case "实用新型专利":
		years = 10
	case "外观设计专利":
		years = 15
	default:
		years = 20
	}

	return applicationDate.AddDate(years, 0, 0)
}

// calculateAndUpdateFeeSchedule 计算并更新费用计划信息
func (p *PatentParser) calculateAndUpdateFeeSchedule(schedule *model.PatentFeeSchedule) error {
	// 计算首年度缴费截止日期
	firstFeeDueDate := schedule.ApplicationDate.AddDate(schedule.FirstAnnualFeeYear-1, 0, 0)

	// 计算最后年度缴费截止日期
	lastFeeDueDate := schedule.ApplicationDate.AddDate(schedule.LastFeeYear-1, 0, 0)

	// 计算下次缴费信息
	nextFeeInfo := p.calculateNextFeeInfo(schedule.ApplicationDate, schedule.FirstAnnualFeeYear, schedule.LastFeeYear)

	// 计算总费用金额
	totalFeeAmount := p.calculateTotalFeeAmount(schedule.PatentType, schedule.FirstAnnualFeeYear, schedule.LastFeeYear)

	// 更新费用计划
	schedule.FirstFeeDueDate = firstFeeDueDate
	schedule.LastFeeDueDate = lastFeeDueDate
	schedule.NextFeeDueDate = nextFeeInfo.DueDate
	schedule.NextFeeYear = nextFeeInfo.Year
	schedule.NextFeeAmount = nextFeeInfo.Amount
	schedule.TotalFeeAmount = totalFeeAmount
	schedule.PaymentStatus = p.determinePaymentStatus(nextFeeInfo.DueDate)

	// 保存到数据库
	if err := p.db.Save(schedule).Error; err != nil {
		return fmt.Errorf("更新费用计划失败: %v", err)
	}

	log.Printf("✅ 费用计划计算完成: %s, 下次缴费: %d年, 金额: %.2f",
		schedule.SHENQINGBH, schedule.NextFeeYear, schedule.NextFeeAmount)

	return nil
}

// NextFeeInfo 下次缴费信息
type NextFeeInfo struct {
	Year    int       `json:"year"`
	Amount  float64   `json:"amount"`
	DueDate time.Time `json:"due_date"`
}

// calculateNextFeeInfo 计算下次缴费信息
func (p *PatentParser) calculateNextFeeInfo(applicationDate time.Time, firstYear, lastYear int) NextFeeInfo {
	now := time.Now()
	currentYear := now.Year()

	// 计算当前应该缴费的年度
	applicationYear := applicationDate.Year()
	shouldPayYear := currentYear - applicationYear + 1

	log.Printf("🔍 缴费计算调试 - 申请日: %s, 当前年: %d, 申请年: %d, 计算年度: %d, 首年: %d, 末年: %d",
		applicationDate.Format("2006-01-02"), currentYear, applicationYear, shouldPayYear, firstYear, lastYear)

	// 确保在有效范围内
	if shouldPayYear < firstYear {
		shouldPayYear = firstYear
		log.Printf("  调整到首年: %d", shouldPayYear)
	} else if shouldPayYear > lastYear {
		shouldPayYear = lastYear
		log.Printf("  调整到末年: %d", shouldPayYear)
	}

	// 计算今年的缴费截止日期
	thisYearDueDate := applicationDate.AddDate(shouldPayYear-1, 0, 0)
	log.Printf("  今年缴费截止日: %s", thisYearDueDate.Format("2006-01-02"))

	// 如果今年的缴费截止日期已经过了，尝试计算明年的缴费截止日期
	if now.After(thisYearDueDate) {
		nextYear := shouldPayYear + 1
		log.Printf("  今年已过期，尝试计算明年: %d", nextYear)
		// 确保不超过最后年度
		if nextYear <= lastYear {
			shouldPayYear = nextYear
			thisYearDueDate = applicationDate.AddDate(shouldPayYear-1, 0, 0)
			log.Printf("  调整为明年缴费截止日: %s", thisYearDueDate.Format("2006-01-02"))
		} else {
			log.Printf("  已是最后一年，保持当前年度")
		}
		// 如果已经是最后一年了，就保持当前年度，但状态会显示为过期
	}

	// 计算缴费金额
	amount := p.getFeeAmountByYear(shouldPayYear)

	log.Printf("  最终结果 - 缴费年度: %d, 缴费截止日: %s, 金额: %.2f",
		shouldPayYear, thisYearDueDate.Format("2006-01-02"), amount)

	return NextFeeInfo{
		Year:    shouldPayYear,
		Amount:  amount,
		DueDate: thisYearDueDate,
	}
}

// calculateTotalFeeAmount 计算总费用金额
func (p *PatentParser) calculateTotalFeeAmount(patentType model.PatentType, firstYear, lastYear int) float64 {
	total := 0.0
	for year := firstYear; year <= lastYear; year++ {
		total += p.getFeeAmountByYear(year)
	}
	return total
}

// getFeeAmountByYear 根据年度获取费用金额
func (p *PatentParser) getFeeAmountByYear(year int) float64 {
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
func (p *PatentParser) determinePaymentStatus(dueDate time.Time) string {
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

// updateNoticeNextFeeDueDays 更新通知书的距离缴费日天数
func (p *PatentParser) updateNoticeNextFeeDueDays(notice *model.PatentNotice) error {
	// 检查是否是专利相关通知书
	if !p.isPatentNotice(notice) {
		return nil // 不是专利通知书，跳过
	}

	// 检查是否有申请编号和申请日期
	if notice.SHENQINGBH == "" || notice.SHENQINGR == nil {
		return nil
	}

	// 确定专利类型
	patentType := p.determinePatentType(notice.SHENQINGBH, notice.TONGZHISMC)

	// 计算缴费年度
	firstYear, lastYear := p.calculateFeeYears(patentType)

	// 计算下次缴费信息
	nextFeeInfo := p.calculateNextFeeInfo(*notice.SHENQINGR, firstYear, lastYear)

	// 计算距离缴费日的天数
	now := time.Now()
	daysUntilDue := int(nextFeeInfo.DueDate.Sub(now).Hours() / 24)

	// 更新通知书
	if err := p.db.Model(notice).Update("next_fee_due_days", daysUntilDue).Error; err != nil {
		return fmt.Errorf("更新通知书缴费日天数失败: %v", err)
	}

	log.Printf("✅ 更新通知书缴费日天数: %s, 距离缴费日: %d天", notice.SHENQINGBH, daysUntilDue)

	return nil
}

// generateUnifiedReminders 生成统一提醒
func (p *PatentParser) generateUnifiedReminders(notice *model.PatentNotice) error {
	// 创建提醒生成器
	reminderGenerator := NewReminderGenerator(p.db)

	// 为通知书生成提醒
	return reminderGenerator.GenerateRemindersForNotice(notice)
}
