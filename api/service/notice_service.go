package service

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	"patent-api/api/dao"
	"patent-api/internal/model"
	"patent-api/internal/parser"
	"patent-api/utils"
)

// NoticeService 通知书业务服务
type NoticeService struct {
	db        *gorm.DB
	noticeDAO *dao.NoticeDAO
	parser    *parser.PatentParser
}

// NewNoticeService 创建通知书服务
func NewNoticeService(db *gorm.DB) *NoticeService {
	return &NoticeService{
		db:        db,
		noticeDAO: dao.NewNoticeDAO(db),
		parser:    parser.NewPatentParser(db),
	}
}

// UploadRequest 上传请求
type UploadRequest struct {
	File   multipart.File        `json:"-"`
	Header *multipart.FileHeader `json:"-"`
}

// UploadResult 上传结果
type UploadResult struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	ProcessedFiles   int    `json:"processedFiles"`
	TotalNotices     int    `json:"totalNotices"`
	TotalAttachments int    `json:"totalAttachments"`
	ErrorCount       int    `json:"errorCount"`
}

// UploadZipFile 上传并解析ZIP文件
func (s *NoticeService) UploadZipFile(file multipart.File, header *multipart.FileHeader) (*UploadResult, error) {
	// 创建上传目录
	uploadDir := "uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, fmt.Errorf("创建上传目录失败: %v", err)
	}

	// 保存上传的文件
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
	filePath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("创建文件失败: %v", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		return nil, fmt.Errorf("保存文件失败: %v", err)
	}

	// 解析ZIP文件
	parseUtil := utils.NewPatentParserUtil(s.db)
	extractDir := filepath.Join("uploads", "extracted", fmt.Sprintf("%d", time.Now().Unix()))
	result, err := parseUtil.ParseFromZipFile(filePath, extractDir)
	if err != nil {
		return &UploadResult{
			Success: false,
			Message: fmt.Sprintf("解析ZIP文件失败: %v", err),
		}, nil
	}

	return &UploadResult{
		Success:          result.Success,
		Message:          result.Message,
		ProcessedFiles:   result.ProcessedFiles,
		TotalNotices:     result.TotalNotices,
		TotalAttachments: result.TotalAttachments,
		ErrorCount:       result.ErrorCount,
	}, nil
}

// UploadZipFromPath 从文件路径上传并解析ZIP文件
func (s *NoticeService) UploadZipFromPath(zipPath string) (*UploadResult, error) {
	// 检查文件是否存在
	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("文件不存在: %s", zipPath)
	}

	// 检查文件扩展名
	if !strings.HasSuffix(strings.ToLower(zipPath), ".zip") {
		return nil, fmt.Errorf("文件格式错误，请选择ZIP文件")
	}

	// 解析ZIP文件
	parseUtil := utils.NewPatentParserUtil(s.db)
	extractDir := filepath.Join("uploads", "extracted", fmt.Sprintf("%d", time.Now().Unix()))
	result, err := parseUtil.ParseFromZipFile(zipPath, extractDir)
	if err != nil {
		return &UploadResult{
			Success: false,
			Message: fmt.Sprintf("解析ZIP文件失败: %v", err),
		}, nil
	}

	return &UploadResult{
		Success:          result.Success,
		Message:          result.Message,
		ProcessedFiles:   result.ProcessedFiles,
		TotalNotices:     result.TotalNotices,
		TotalAttachments: result.TotalAttachments,
		ErrorCount:       result.ErrorCount,
	}, nil
}

// GetNoticeList 获取通知书列表
func (s *NoticeService) GetNoticeList(query *dao.NoticeListQuery) (*dao.NoticeListResult, error) {
	return s.noticeDAO.GetNoticeList(query)
}

// GetNoticeByID 根据ID获取通知书信息
func (s *NoticeService) GetNoticeByID(id uint) (*model.PatentNotice, error) {
	return s.noticeDAO.GetNoticeByID(id)
}

// GetNoticeDetail 获取通知书详情（通过编号）
func (s *NoticeService) GetNoticeDetail(tongzhisbh string) (map[string]interface{}, error) {
	// 获取通知书基本信息
	notice, err := s.noticeDAO.GetNoticeByTongzhisbh(tongzhisbh)
	if err != nil {
		return nil, err
	}

	// 获取通知书附件（使用TONGZHISID查询）
	attachments, err := s.noticeDAO.GetNoticeAttachmentsByTongzhisid(notice.TONGZHISID)
	if err != nil {
		return nil, err
	}

	// 解析详细XML信息
	detailXMLInfo := s.parseDetailXMLInfo(notice)

	return map[string]interface{}{
		"notice":        notice,
		"attachments":   attachments,
		"tongzhisid":    notice.TONGZHISID, // 添加TONGZHISID到返回结果
		"detailXMLInfo": detailXMLInfo,     // 添加详细XML信息
	}, nil
}

// GetNoticeDetailByTongzhisid 获取通知书详情（通过通知书ID）
func (s *NoticeService) GetNoticeDetailByTongzhisid(tongzhisid string) (map[string]interface{}, error) {
	// 获取通知书基本信息
	notice, err := s.noticeDAO.GetNoticeByTongzhisid(tongzhisid)
	if err != nil {
		return nil, err
	}

	// 获取通知书附件
	attachments, err := s.noticeDAO.GetNoticeAttachmentsByTongzhisid(tongzhisid)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"notice":      notice,
		"attachments": attachments,
		"tongzhisid":  tongzhisid,
	}, nil
}

// GetNoticeStats 获取统计信息
func (s *NoticeService) GetNoticeStats() (map[string]interface{}, error) {
	return s.noticeDAO.GetNoticeStats()
}

// GetExpiredNotices 获取即将到期的通知书
func (s *NoticeService) GetExpiredNotices(days int) ([]map[string]interface{}, error) {
	notices, err := s.noticeDAO.GetExpiredNotices(days)
	if err != nil {
		return nil, err
	}

	// 转换为map格式
	result := make([]map[string]interface{}, len(notices))
	for i, notice := range notices {
		result[i] = map[string]interface{}{
			"id":         notice.ID,
			"tongzhisbh": notice.TONGZHISBH,
			"shenqingbh": notice.SHENQINGBH,
			"famingmc":   notice.FAMINGMC,
			"tongzhismc": notice.TONGZHISMC,
			"fawenrq":    notice.FAWENRQ,
			"dafurq":     notice.DAFURQ,
			"zhuangtai":  notice.ZHUANGTAI,
		}
	}

	return result, nil
}

// UpdateNoticeStatus 更新通知书状态
func (s *NoticeService) UpdateNoticeStatus(tongzhisbh, status string) error {
	// 先根据通知书编号获取ID
	notice, err := s.noticeDAO.GetNoticeByTongzhisbh(tongzhisbh)
	if err != nil {
		return err
	}
	return s.noticeDAO.UpdateNoticeStatus(notice.ID, status)
}

// GetNoticeAttachments 获取通知书附件（通过编号查询，但使用TONGZHISID关联）
func (s *NoticeService) GetNoticeAttachments(tongzhisbh string) ([]model.PatentAttachment, error) {
	// 先通过编号获取通知书，获得TONGZHISID
	notice, err := s.noticeDAO.GetNoticeByTongzhisbh(tongzhisbh)
	if err != nil {
		return nil, err
	}

	// 使用TONGZHISID查询附件
	return s.noticeDAO.GetNoticeAttachmentsByTongzhisid(notice.TONGZHISID)
}

// DeleteNotice 删除通知书
func (s *NoticeService) DeleteNotice(tongzhisbh string) error {
	// 先根据通知书编号获取ID
	notice, err := s.noticeDAO.GetNoticeByTongzhisbh(tongzhisbh)
	if err != nil {
		return err
	}
	return s.noticeDAO.DeleteNotice(notice.ID)
}

// SearchNotices 搜索通知书
func (s *NoticeService) SearchNotices(keyword string, page, pageSize int) (*dao.NoticeListResult, error) {
	query := &dao.NoticeListQuery{
		Keyword:  keyword,
		Page:     page,
		PageSize: pageSize,
	}
	return s.noticeDAO.GetNoticeList(query)
}

// GetNoticePreview 获取通知书预览信息
func (s *NoticeService) GetNoticePreview(id uint) (map[string]interface{}, error) {
	notice, err := s.noticeDAO.GetNoticeByID(id)
	if err != nil {
		return nil, err
	}

	// 获取通知书附件，包含TIF文件路径信息（使用TONGZHISID查询）
	attachments, err := s.noticeDAO.GetNoticeAttachmentsByTongzhisid(notice.TONGZHISID)
	if err != nil {
		return nil, err
	}

	imageFiles := []map[string]interface{}{}
	pdfFiles := []map[string]interface{}{}
	otherFiles := []map[string]interface{}{}

	// 处理附件中的TIF文件路径
	for _, attachment := range attachments {
		// 如果附件有保存的TIF文件路径
		if attachment.TifFilePaths != "" {
			var tifPaths []string
			if err := json.Unmarshal([]byte(attachment.TifFilePaths), &tifPaths); err == nil {
				for _, tifPath := range tifPaths {
					// 检查文件是否存在
					if info, err := os.Stat(tifPath); err == nil {
						imageFiles = append(imageFiles, map[string]interface{}{
							"name": filepath.Base(tifPath),
							"path": tifPath,
							"size": info.Size(),
							"type": filepath.Ext(tifPath),
						})
					}
				}
			}
		}

		// 处理其他附件文件 - 使用正确的字段名
		if attachment.RelativePath != "" {
			ext := strings.ToLower(filepath.Ext(attachment.FUJIANMC))
			fileInfo := map[string]interface{}{
				"name": attachment.FUJIANMC,
				"path": attachment.RelativePath,
				"type": ext,
			}

			switch ext {
			case ".pdf":
				pdfFiles = append(pdfFiles, fileInfo)
			case ".jpg", ".jpeg", ".png", ".gif", ".bmp":
				imageFiles = append(imageFiles, fileInfo)
			default:
				otherFiles = append(otherFiles, fileInfo)
			}
		}
	}

	return map[string]interface{}{
		"notice":     notice,
		"imageFiles": imageFiles,
		"pdfFiles":   pdfFiles,
		"otherFiles": otherFiles,
		"totalFiles": len(imageFiles) + len(pdfFiles) + len(otherFiles),
		"version":    "enhanced_with_tif_scanning",
	}, nil
}

// GetNoticePreviewNew 获取通知书预览信息（新版本）
func (s *NoticeService) GetNoticePreviewNew(id uint) (map[string]interface{}, error) {
	notice, err := s.noticeDAO.GetNoticeByID(id)
	if err != nil {
		return nil, err
	}

	// 构建基础目录路径
	baseDir := ""
	if notice.ListXMLPath != "" {
		baseDir = filepath.Dir(notice.ListXMLPath)
	} else if notice.ZipFilePath != "" {
		baseDir = filepath.Dir(notice.ZipFilePath)
	}

	imageFiles := []map[string]interface{}{}
	pdfFiles := []map[string]interface{}{}
	otherFiles := []map[string]interface{}{}

	// 扫描文件系统
	if baseDir != "" {
		filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}

			ext := strings.ToLower(filepath.Ext(info.Name()))
			fileInfo := map[string]interface{}{
				"name": info.Name(),
				"path": path,
				"size": info.Size(),
				"type": ext,
			}

			switch ext {
			case ".pdf":
				pdfFiles = append(pdfFiles, fileInfo)
			case ".tif", ".tiff", ".jpg", ".jpeg", ".png", ".gif", ".bmp":
				imageFiles = append(imageFiles, fileInfo)
			case ".xml", ".txt", ".zip":
				// 跳过元数据文件
			default:
				otherFiles = append(otherFiles, fileInfo)
			}
			return nil
		})
	}

	return map[string]interface{}{
		"notice":     notice,
		"imageFiles": imageFiles,
		"pdfFiles":   pdfFiles,
		"otherFiles": otherFiles,
		"totalFiles": len(imageFiles) + len(pdfFiles) + len(otherFiles),
		"version":    "filesystem_scanning",
	}, nil
}

// isZipFile 检查是否为ZIP文件
func isZipFile(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".zip"
}

// ClearDatabaseAndFiles 清空数据库和所有附件文件
func (s *NoticeService) ClearDatabaseAndFiles() error {
	log.Println("🗑️  开始清空数据库和文件...")

	// 1. 清空所有数据表
	tables := []interface{}{
		&model.PatentNotice{},
		&model.PatentAttachment{},
		&model.NoticeDetail{},
		&model.PatentFeeRecord{},
		&model.PatentFeeSchedule{},
		&model.FeeReminder{},
		&model.PatentCustomer{},
		&model.PatentAgent{},
		&model.PatentBusiness{},
		&model.PatentMediaFile{},
	}

	for _, table := range tables {
		if err := s.db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(table).Error; err != nil {
			return fmt.Errorf("清空表失败: %v", err)
		}
	}

	// 2. 清理上传文件目录
	uploadsDir := "uploads"
	if _, err := os.Stat(uploadsDir); err == nil {
		if err := os.RemoveAll(uploadsDir); err != nil {
			log.Printf("警告: 删除uploads目录失败: %v", err)
		}
	}

	// 3. 重新创建uploads目录
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		return fmt.Errorf("创建uploads目录失败: %v", err)
	}

	log.Println("✅ 数据库和文件清理完成")
	return nil
}

// ScanAttachmentsByPattern 根据路径规律扫描附件
func (s *NoticeService) ScanAttachmentsByPattern(tongzhisbh string) (map[string]interface{}, error) {
	extractedDir := "uploads/extracted"

	var pdfFiles []map[string]interface{}
	var tifFiles []map[string]interface{}

	// 扫描解压目录
	if _, err := os.Stat(extractedDir); os.IsNotExist(err) {
		return map[string]interface{}{
			"pdfFiles": pdfFiles,
			"tifFiles": tifFiles,
			"message":  "解压目录不存在",
		}, nil
	}

	// 递归扫描目录
	err := filepath.Walk(extractedDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略错误，继续扫描
		}

		if info.IsDir() {
			return nil
		}

		// 获取相对于extractedDir的路径
		relPath, _ := filepath.Rel(extractedDir, path)
		pathParts := strings.Split(relPath, string(os.PathSeparator))

		if len(pathParts) < 4 {
			return nil // 路径层级不够
		}

		// 检查是否符合路径规律
		var isValidPath bool
		var fileType string

		ext := strings.ToLower(filepath.Ext(info.Name()))

		// PDF路径检查: 1465214RM56E4B93CA/1465214RM56E4B93/1465214RM56E4B93/1465214RM56E4B93.pdf
		if ext == ".pdf" && s.isPDFPathPattern(pathParts, tongzhisbh) {
			isValidPath = true
			fileType = "pdf"
		}

		// TIF路径检查: GA000174073871/GA000174073871/GA000174073871/000001.tif
		if (ext == ".tif" || ext == ".tiff") && s.isTIFPathPattern(pathParts, tongzhisbh) {
			isValidPath = true
			fileType = "tif"
		}

		if isValidPath {
			fileInfo := map[string]interface{}{
				"name":     info.Name(),
				"path":     path,
				"size":     info.Size(),
				"modTime":  info.ModTime().Format("2006-01-02 15:04:05"),
				"exists":   true,
				"relPath":  relPath,
				"pathType": s.getPathType(pathParts),
			}

			if fileType == "pdf" {
				pdfFiles = append(pdfFiles, fileInfo)
			} else if fileType == "tif" {
				tifFiles = append(tifFiles, fileInfo)
			}
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("扫描目录失败: %v", err)
	}

	return map[string]interface{}{
		"pdfFiles":   pdfFiles,
		"tifFiles":   tifFiles,
		"totalPDF":   len(pdfFiles),
		"totalTIF":   len(tifFiles),
		"tongzhisbh": tongzhisbh,
	}, nil
}

// isPDFPathPattern 检查是否符合PDF路径模式
func (s *NoticeService) isPDFPathPattern(pathParts []string, tongzhisbh string) bool {
	if len(pathParts) < 4 {
		return false
	}

	// 检查路径中是否包含通知书编号的变体
	// 例如: 1465214RM56E4B93CA -> 1465214RM56E4B93 -> 1465214RM56E4B93
	for i := 0; i < len(pathParts)-1; i++ {
		part := strings.ToLower(pathParts[i])
		if strings.Contains(part, strings.ToLower(tongzhisbh)) ||
			strings.Contains(strings.ToLower(tongzhisbh), part) {
			return true
		}
	}

	return false
}

// isTIFPathPattern 检查是否符合TIF路径模式
func (s *NoticeService) isTIFPathPattern(pathParts []string, tongzhisbh string) bool {
	if len(pathParts) < 4 {
		return false
	}

	// GA000174073871/GA000174073871/GA000174073871/000001.tif
	// 检查前3层是否都是通知书编号
	for i := 0; i < 3 && i < len(pathParts)-1; i++ {
		part := strings.ToLower(pathParts[i])
		if strings.Contains(part, strings.ToLower(tongzhisbh)) ||
			strings.Contains(strings.ToLower(tongzhisbh), part) {
			return true
		}
	}

	return false
}

// getPathType 获取路径类型描述
func (s *NoticeService) getPathType(pathParts []string) string {
	if len(pathParts) >= 4 {
		// 检查是否是三层相同目录结构
		if len(pathParts) >= 4 && pathParts[0] == pathParts[1] && pathParts[1] == pathParts[2] {
			return "三层嵌套目录"
		}
	}
	return "标准目录"
}

// SaveAttachmentRecords 保存附件记录到数据库
func (s *NoticeService) SaveAttachmentRecords(tongzhisbh string, pdfFiles, tifFiles []map[string]interface{}) error {
	// 先通过编号获取通知书，获得TONGZHISID
	notice, err := s.noticeDAO.GetNoticeByTongzhisbh(tongzhisbh)
	if err != nil {
		return fmt.Errorf("获取通知书信息失败: %v", err)
	}

	// 先删除现有的附件记录（使用TONGZHISID）
	if err := s.db.Where("tongzhisid = ?", notice.TONGZHISID).Delete(&model.PatentAttachment{}).Error; err != nil {
		return fmt.Errorf("删除现有附件记录失败: %v", err)
	}

	// 保存PDF文件记录
	for i, pdfFile := range pdfFiles {
		attachment := model.PatentAttachment{
			FUJIANBH:     fmt.Sprintf("%s_PDF_%d", notice.TONGZHISID, i+1), // 使用TONGZHISID作为编号
			TONGZHISID:   notice.TONGZHISID,                                // 使用TONGZHISID作为关联键
			TONGZHISBH:   tongzhisbh,                                       // 保留编号用于显示
			WENJIANLX:    "DOCUMENT",
			FUJIANLX:     ".pdf",
			FUJIANMC:     pdfFile["name"].(string),
			FUJIANDX:     fmt.Sprintf("%d", pdfFile["size"].(int64)),
			FilePath:     pdfFile["path"].(string),
			RelativePath: pdfFile["relPath"].(string),
			FileExists:   true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if err := s.db.Create(&attachment).Error; err != nil {
			log.Printf("保存PDF附件记录失败: %v", err)
		}
	}

	// 保存TIF文件记录
	for i, tifFile := range tifFiles {
		attachment := model.PatentAttachment{
			FUJIANBH:     fmt.Sprintf("%s_TIF_%d", notice.TONGZHISID, i+1), // 使用TONGZHISID作为编号
			TONGZHISID:   notice.TONGZHISID,                                // 使用TONGZHISID作为关联键
			TONGZHISBH:   tongzhisbh,                                       // 保留编号用于显示
			WENJIANLX:    "IMAGE",
			FUJIANLX:     ".tif",
			FUJIANMC:     tifFile["name"].(string),
			FUJIANDX:     fmt.Sprintf("%d", tifFile["size"].(int64)),
			FilePath:     tifFile["path"].(string),
			RelativePath: tifFile["relPath"].(string),
			FileExists:   true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if err := s.db.Create(&attachment).Error; err != nil {
			log.Printf("保存TIF附件记录失败: %v", err)
		}
	}

	return nil
}

// ProcessAttachmentsAfterUpload 上传后处理附件
func (s *NoticeService) ProcessAttachmentsAfterUpload() error {
	// 获取所有通知书
	var notices []model.PatentNotice
	if err := s.db.Find(&notices).Error; err != nil {
		return fmt.Errorf("获取通知书列表失败: %v", err)
	}

	processedCount := 0
	for _, notice := range notices {
		// 扫描每个通知书的附件
		result, err := s.ScanAttachmentsByPattern(notice.TONGZHISBH)
		if err != nil {
			log.Printf("扫描通知书 %s 附件失败: %v", notice.TONGZHISBH, err)
			continue
		}

		// 保存附件记录
		pdfFiles := result["pdfFiles"].([]map[string]interface{})
		tifFiles := result["tifFiles"].([]map[string]interface{})

		if len(pdfFiles) > 0 || len(tifFiles) > 0 {
			if err := s.SaveAttachmentRecords(notice.TONGZHISBH, pdfFiles, tifFiles); err != nil {
				log.Printf("保存通知书 %s 附件记录失败: %v", notice.TONGZHISBH, err)
			} else {
				processedCount++
				log.Printf("✅ 通知书 %s: 找到 %d 个PDF, %d 个TIF",
					notice.TONGZHISBH, len(pdfFiles), len(tifFiles))
			}
		}
	}

	log.Printf("📁 附件处理完成，共处理 %d 个通知书", processedCount)
	return nil
}

// parseDetailXMLInfo 解析详细XML信息
func (s *NoticeService) parseDetailXMLInfo(notice *model.PatentNotice) map[string]interface{} {
	detailInfo := make(map[string]interface{})

	// 如果没有详细XML路径，返回空信息
	if notice.DetailXMLPath == "" {
		return detailInfo
	}

	// 尝试解析详细XML文件
	xmlData, err := s.parseDetailXMLFile(notice.DetailXMLPath)
	if err != nil {
		log.Printf("解析详细XML文件失败: %v", err)
		return detailInfo
	}

	return xmlData
}

// parseDetailXMLFile 解析详细XML文件
func (s *NoticeService) parseDetailXMLFile(xmlPath string) (map[string]interface{}, error) {
	// 检查文件是否存在
	if _, err := os.Stat(xmlPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("XML文件不存在: %s", xmlPath)
	}

	// 读取XML文件内容
	xmlContent, err := ioutil.ReadFile(xmlPath)
	if err != nil {
		return nil, fmt.Errorf("读取XML文件失败: %v", err)
	}

	// 解析XML内容
	return s.parseXMLContent(xmlContent)
}

// parseXMLContent 解析XML内容
func (s *NoticeService) parseXMLContent(xmlContent []byte) (map[string]interface{}, error) {
	// 使用现有的DetailXMLData结构解析
	var detailXML model.DetailXMLData
	if err := xml.Unmarshal(xmlContent, &detailXML); err != nil {
		return nil, fmt.Errorf("XML解析失败: %v", err)
	}

	// 转换为map格式
	result := make(map[string]interface{})

	// 基本信息
	result["postcode"] = detailXML.PostCode.Text
	result["address_info"] = detailXML.AddressInfo.Text
	result["receiver_name"] = detailXML.ReceiverName.Text
	result["application_number"] = detailXML.ApplicationNumber.Text
	result["invention_title"] = detailXML.InventionTitle.Text

	// 通知书发文信息
	noticeSent := make(map[string]interface{})
	noticeSent["notice_sent_serial"] = detailXML.NoticeSent.NoticeSentSerial.Text
	noticeSent["notice_sent_date"] = detailXML.NoticeSent.NoticeSentDate.Text
	noticeSent["notice_sent_type"] = detailXML.NoticeSent.NoticeSentType.Text
	result["notice_sent"] = noticeSent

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
	patentAgency["agency_code"] = detailXML.PatentAgency.AgencyCode.Text

	var agentInfos []map[string]interface{}
	for _, agent := range detailXML.PatentAgency.AgentInfo {
		agentInfos = append(agentInfos, map[string]interface{}{
			"agent_name":   agent.AgentName.Text,
			"agent_workid": agent.AgentWorkid.Text,
			"agent_phone":  agent.AgentPhone.Text,
			"seq":          agent.Seq,
		})
	}
	patentAgency["agent_infos"] = agentInfos
	result["patent_agency"] = patentAgency

	// 其他信息
	result["examiner_name"] = detailXML.ExaminerName.Text
	result["department"] = detailXML.Department.Text
	result["notice_template_code"] = detailXML.NoticeTemplateCode.Text
	result["notice_version"] = detailXML.NoticeVersion.Text

	// 尝试解析费用信息（如果存在）
	feeInfo := s.parseFeeInfoFromXML(xmlContent)
	if len(feeInfo) > 0 {
		result["fee_info"] = feeInfo
	}

	// 尝试解析其他字段（如费减请求日期、缴费截止日期等）
	otherInfo := s.parseOtherInfoFromXML(xmlContent)
	if len(otherInfo) > 0 {
		result["other_info"] = otherInfo
	}

	return result, nil
}

// parseFeeInfoFromXML 从XML中解析费用信息
func (s *NoticeService) parseFeeInfoFromXML(xmlContent []byte) map[string]interface{} {
	feeInfo := make(map[string]interface{})

	// 使用正则表达式或字符串匹配来提取费用信息
	xmlStr := string(xmlContent)

	// 提取费用总计
	if strings.Contains(xmlStr, "<fee_total") {
		start := strings.Index(xmlStr, "<fee_total")
		if start != -1 {
			end := strings.Index(xmlStr[start:], "</fee_total>")
			if end != -1 {
				feeSection := xmlStr[start : start+end]
				// 提取金额
				if tagStart := strings.Index(feeSection, ">"); tagStart != -1 {
					amount := strings.TrimSpace(feeSection[tagStart+1:])
					feeInfo["fee_total"] = amount
				}
			}
		}
	}

	// 提取费用明细
	if strings.Contains(xmlStr, "<fee_info_all") {
		fees := []map[string]interface{}{}

		// 简单的费用项目提取（可以根据需要改进）
		feeNames := []string{"权利要求附加费", "优先权要求费", "申请费", "说明书附加费"}
		for _, feeName := range feeNames {
			if strings.Contains(xmlStr, feeName) {
				// 尝试提取对应的金额
				fees = append(fees, map[string]interface{}{
					"fee_name": feeName,
					"amount":   "待解析", // 可以进一步完善解析逻辑
				})
			}
		}

		if len(fees) > 0 {
			feeInfo["fee_details"] = fees
		}
	}

	return feeInfo
}

// parseOtherInfoFromXML 从XML中解析其他信息
func (s *NoticeService) parseOtherInfoFromXML(xmlContent []byte) map[string]interface{} {
	otherInfo := make(map[string]interface{})
	xmlStr := string(xmlContent)

	// 提取费减请求日期
	if strings.Contains(xmlStr, "<cost_slow_req_date") {
		if start := strings.Index(xmlStr, "<cost_slow_req_date"); start != -1 {
			if end := strings.Index(xmlStr[start:], "</cost_slow_req_date>"); end != -1 {
				section := xmlStr[start : start+end]
				if tagStart := strings.Index(section, ">"); tagStart != -1 {
					date := strings.TrimSpace(section[tagStart+1:])
					otherInfo["cost_slow_req_date"] = date
				}
			}
		}
	}

	// 提取不同意减缓原因
	if strings.Contains(xmlStr, "<no_cost_slow_reason") {
		if start := strings.Index(xmlStr, "<no_cost_slow_reason"); start != -1 {
			if end := strings.Index(xmlStr[start:], "</no_cost_slow_reason>"); end != -1 {
				section := xmlStr[start : start+end]
				if tagStart := strings.Index(section, ">"); tagStart != -1 {
					reason := strings.TrimSpace(section[tagStart+1:])
					otherInfo["no_cost_slow_reason"] = reason
				}
			}
		}
	}

	// 提取缴费截止日期
	if strings.Contains(xmlStr, "<pay_deadline_date") {
		if start := strings.Index(xmlStr, "<pay_deadline_date"); start != -1 {
			if end := strings.Index(xmlStr[start:], "</pay_deadline_date>"); end != -1 {
				section := xmlStr[start : start+end]
				if tagStart := strings.Index(section, ">"); tagStart != -1 {
					date := strings.TrimSpace(section[tagStart+1:])
					otherInfo["pay_deadline_date"] = date
				}
			}
		}
	}

	return otherInfo
}

// GetNoticeDetailByID 获取通知书详情（通过ID）
func (s *NoticeService) GetNoticeDetailByID(id uint) (map[string]interface{}, error) {
	// 获取通知书基本信息
	notice, err := s.noticeDAO.GetNoticeByID(id)
	if err != nil {
		return nil, err
	}

	// 获取通知书附件（使用TONGZHISID查询）
	attachments, err := s.noticeDAO.GetNoticeAttachmentsByTongzhisid(notice.TONGZHISID)
	if err != nil {
		return nil, err
	}

	// 解析详细XML信息
	detailXMLInfo := s.parseDetailXMLInfo(notice)

	return map[string]interface{}{
		"notice":        notice,
		"attachments":   attachments,
		"tongzhisid":    notice.TONGZHISID, // 添加TONGZHISID到返回结果
		"detailXMLInfo": detailXMLInfo,     // 添加详细XML信息
	}, nil
}

// UpdateNoticeStatusByID 更新通知书状态（通过ID）
func (s *NoticeService) UpdateNoticeStatusByID(id uint, status string) error {
	return s.noticeDAO.UpdateNoticeStatus(id, status)
}

// DeleteNoticeByID 删除通知书（通过ID）
func (s *NoticeService) DeleteNoticeByID(id uint) error {
	return s.noticeDAO.DeleteNotice(id)
}

// GetNoticeListWithDetails 获取通知书列表（包含详细信息、附件、XML文件信息，英文字段）
func (s *NoticeService) GetNoticeListWithDetails(query *dao.NoticeListQuery) (*dao.NoticeListResultEN, error) {
	return s.noticeDAO.GetNoticeListWithDetails(query)
}
