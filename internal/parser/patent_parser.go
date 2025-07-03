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

	fmt.Println("=== 解析完成 ===")
	p.printStats()
	return nil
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

	// 解析日期
	var fawenrq *time.Time
	if listData.TongzhiInfo.Shuxingxx.Fawenr != "" {
		if parsedTime, err := time.Parse("20060102", listData.TongzhiInfo.Shuxingxx.Fawenr); err == nil {
			fawenrq = &parsedTime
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
		FAWENRQ:           fawenrq,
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

	// 处理通知书记录
	if err := p.handleNoticeUpsert(notice); err != nil {
		return fmt.Errorf("保存通知书失败: %v", err)
	}
	p.stats.TotalNotices++

	// 扫描并保存附件
	if err := p.scanAndSaveAttachments(listData.Tongzhisid, listData.TongzhiInfo.Shuxingxx.Tongzhisbm); err != nil {
		log.Printf("⚠️  附件扫描失败 (通知书ID: %s): %v", listData.Tongzhisid, err)
	}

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
	return nil
}

// scanAndSaveAttachments 根据已知规律直接验证附件文件
func (p *PatentParser) scanAndSaveAttachments(tongzhisid, tongzhisbh string) error {
	log.Printf("🔍 开始验证附件 - 通知书ID: %s, 编号: %s", tongzhisid, tongzhisbh)

	baseDir := "uploads/extracted"
	var pdfFiles, tifFiles []string

	// 首先找到时间戳目录
	timestampDirs, err := filepath.Glob(filepath.Join(baseDir, "*"))
	if err != nil {
		log.Printf("扫描时间戳目录失败: %v", err)
		return nil
	}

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
		attachment := &model.PatentAttachment{
			FUJIANBH:     fmt.Sprintf("%s_TIF_%d", tongzhisid, i+1), // 使用通知书ID作为附件编号
			TONGZHISID:   tongzhisid,                                // 使用TONGZHISID作为主要关联键
			TONGZHISBH:   tongzhisbh,                                // 保留编号用于显示
			WENJIANLX:    "IMAGE",
			FUJIANLX:     ".tif",
			FUJIANMC:     fmt.Sprintf("通知书图片%d", i+1),
			WENJIANBH:    filepath.Base(tifPath),
			FilePath:     tifPath,
			RelativePath: strings.TrimPrefix(tifPath, "uploads/extracted/"),
			FileExists:   true,
			FUJIANDX:     fmt.Sprintf("%d", p.getFileSize(tifPath)),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if err := p.db.Create(attachment).Error; err != nil {
			log.Printf("保存TIF附件失败: %v", err)
		} else {
			attachmentCount++
		}
	}

	// 保存PDF文件
	for i, pdfPath := range pdfFiles {
		attachment := &model.PatentAttachment{
			FUJIANBH:     fmt.Sprintf("%s_PDF_%d", tongzhisid, i+1), // 使用通知书ID作为附件编号
			TONGZHISID:   tongzhisid,                                // 使用TONGZHISID作为主要关联键
			TONGZHISBH:   tongzhisbh,                                // 保留编号用于显示
			WENJIANLX:    "DOCUMENT",
			FUJIANLX:     ".pdf",
			FUJIANMC:     fmt.Sprintf("专利证书%d", i+1),
			WENJIANBH:    filepath.Base(pdfPath),
			FilePath:     pdfPath,
			RelativePath: strings.TrimPrefix(pdfPath, "uploads/extracted/"),
			FileExists:   true,
			FUJIANDX:     fmt.Sprintf("%d", p.getFileSize(pdfPath)),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if err := p.db.Create(attachment).Error; err != nil {
			log.Printf("保存PDF附件失败: %v", err)
		} else {
			attachmentCount++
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
