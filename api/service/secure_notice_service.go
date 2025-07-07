package service

import (
	"encoding/json"
	"fmt"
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
	"patent-api/security"
	"patent-api/utils"
)

// SecureNoticeService 安全通知书业务服务
type SecureNoticeService struct {
	db              *gorm.DB
	noticeDAO       *dao.NoticeDAO
	parser          *parser.PatentParser
	securityManager *security.SecurityManager
	zipHandler      *security.SecureZipHandler
	fileManager     *security.SecureFileManager
}

// NewSecureNoticeService 创建安全通知书服务
func NewSecureNoticeService(db *gorm.DB) *SecureNoticeService {
	// 初始化安全管理器
	securityManager := security.NewSecurityManager("security/config/security.json")
	if err := securityManager.Initialize(); err != nil {
		log.Printf("安全管理器初始化失败: %v", err)
		// 使用默认配置继续运行
	}

	service := &SecureNoticeService{
		db:              db,
		noticeDAO:       dao.NewNoticeDAO(db),
		parser:          parser.NewPatentParser(db),
		securityManager: securityManager,
		zipHandler:      security.NewSecureZipHandler(securityManager),
		fileManager:     security.NewSecureFileManager(securityManager),
	}

	return service
}

// UploadZipFile 安全上传并解析ZIP文件
func (s *SecureNoticeService) UploadZipFile(file multipart.File, header *multipart.FileHeader) (*UploadResult, error) {
	// 创建上传目录
	uploadDir := "uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, fmt.Errorf("创建上传目录失败: %v", err)
	}

	// 使用安全ZIP处理器处理上传文件
	zipPath, err := s.zipHandler.ProcessUploadedZip(file, header, uploadDir)
	if err != nil {
		return &UploadResult{
			Success: false,
			Message: fmt.Sprintf("处理上传文件失败: %v", err),
		}, nil
	}

	// 解析ZIP文件
	extractDir := filepath.Join("uploads", "extracted", fmt.Sprintf("%d", time.Now().Unix()))
	result, err := s.parseFromZipFileSecurely(zipPath, extractDir)
	if err != nil {
		return &UploadResult{
			Success: false,
			Message: fmt.Sprintf("解析ZIP文件失败: %v", err),
		}, nil
	}

	return result, nil
}

// UploadZipFromPath 从文件路径安全上传并解析ZIP文件
func (s *SecureNoticeService) UploadZipFromPath(zipPath string) (*UploadResult, error) {
	// 检查文件是否存在
	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("文件不存在: %s", zipPath)
	}

	// 验证ZIP文件
	if err := s.zipHandler.ValidateZipFile(zipPath); err != nil {
		return nil, fmt.Errorf("ZIP文件验证失败: %v", err)
	}

	// 处理ZIP文件加密
	if err := s.zipHandler.ProcessUploadedZipFromPath(zipPath); err != nil {
		return nil, fmt.Errorf("处理ZIP文件失败: %v", err)
	}

	// 解析ZIP文件
	extractDir := filepath.Join("uploads", "extracted", fmt.Sprintf("%d", time.Now().Unix()))
	result, err := s.parseFromZipFileSecurely(zipPath, extractDir)
	if err != nil {
		return &UploadResult{
			Success: false,
			Message: fmt.Sprintf("解析ZIP文件失败: %v", err),
		}, nil
	}

	return result, nil
}

// parseFromZipFileSecurely 安全解析ZIP文件
func (s *SecureNoticeService) parseFromZipFileSecurely(zipFilePath, extractDir string) (*UploadResult, error) {
	log.Printf("📦 开始安全处理ZIP文件: %s", zipFilePath)

	// 使用安全ZIP处理器解压文件
	err := s.zipHandler.ExtractZipSecurely(zipFilePath, extractDir)
	if err != nil {
		return nil, fmt.Errorf("安全解压ZIP文件失败: %v", err)
	}

	log.Printf("✅ ZIP文件安全解压完成，解压到: %s", extractDir)

	// 解析解压后的文件
	parseUtil := utils.NewPatentParserUtil(s.db)
	parseResult, err := parseUtil.ParseFromDirectory(extractDir)
	if err != nil {
		return nil, fmt.Errorf("解析目录失败: %v", err)
	}

	// 转换为UploadResult
	return &UploadResult{
		Success:          parseResult.Success,
		Message:          parseResult.Message,
		ProcessedFiles:   parseResult.ProcessedFiles,
		TotalNotices:     parseResult.TotalNotices,
		TotalAttachments: parseResult.TotalAttachments,
		ErrorCount:       parseResult.ErrorCount,
	}, nil
}

// GetNoticePreviewSecure 安全获取通知书预览信息
func (s *SecureNoticeService) GetNoticePreviewSecure(id uint) (map[string]interface{}, error) {
	notice, err := s.noticeDAO.GetNoticeByID(id)
	if err != nil {
		return nil, err
	}

	// 获取通知书附件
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
					// 获取安全文件路径
					fileInfo, err := s.getSecureFileInfo(tifPath)
					if err != nil {
						log.Printf("获取文件信息失败: %s, 错误: %v", tifPath, err)
						continue
					}
					imageFiles = append(imageFiles, fileInfo)
				}
			}
		}

		// 处理其他附件文件
		if attachment.RelativePath != "" {
			fileInfo, err := s.getSecureFileInfo(attachment.RelativePath)
			if err != nil {
				log.Printf("获取文件信息失败: %s, 错误: %v", attachment.RelativePath, err)
				continue
			}

			ext := strings.ToLower(filepath.Ext(attachment.FUJIANMC))
			fileInfo["original_name"] = attachment.FUJIANMC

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
		"notice":          notice,
		"imageFiles":      imageFiles,
		"pdfFiles":        pdfFiles,
		"otherFiles":      otherFiles,
		"totalFiles":      len(imageFiles) + len(pdfFiles) + len(otherFiles),
		"version":         "secure_enhanced",
		"security_status": s.securityManager.GetSecurityStatus(),
	}, nil
}

// getSecureFileInfo 获取安全文件信息
func (s *SecureNoticeService) getSecureFileInfo(filePath string) (map[string]interface{}, error) {
	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("文件不存在: %s", filePath)
	}

	// 获取文件状态
	fileStatus, err := s.fileManager.GetFileStatus(filePath)
	if err != nil {
		return nil, fmt.Errorf("获取文件状态失败: %v", err)
	}

	// 获取文件信息
	info, _ := os.Stat(filePath)

	return map[string]interface{}{
		"name":         filepath.Base(filePath),
		"path":         filePath,
		"size":         info.Size(),
		"type":         filepath.Ext(filePath),
		"modified":     info.ModTime().Format("2006-01-02 15:04:05"),
		"is_encrypted": fileStatus["is_encrypted"],
		"can_decrypt":  fileStatus["can_decrypt"],
	}, nil
}

// GetSecureFilePath 获取用于预览的安全文件路径
func (s *SecureNoticeService) GetSecureFilePath(filePath string) (string, bool, error) {
	return s.zipHandler.GetSecureFilePath(filePath)
}

// CleanupTempFile 清理临时文件
func (s *SecureNoticeService) CleanupTempFile(tempPath string) error {
	return s.zipHandler.CleanupTempFile(tempPath)
}

// ReadXMLFileSecurely 安全读取XML文件
func (s *SecureNoticeService) ReadXMLFileSecurely(xmlPath string) ([]byte, error) {
	return s.fileManager.ReadFileSecurely(xmlPath)
}

// GetSecurityStatus 获取安全状态
func (s *SecureNoticeService) GetSecurityStatus() map[string]interface{} {
	return s.securityManager.GetSecurityStatus()
}

// GetDeviceInfo 获取设备信息
func (s *SecureNoticeService) GetDeviceInfo() map[string]interface{} {
	return s.securityManager.GetDeviceInfo()
}

// RefreshSecurityKey 刷新安全密钥
func (s *SecureNoticeService) RefreshSecurityKey() error {
	return s.securityManager.RefreshKey()
}

// ValidateSecurityConfiguration 验证安全配置
func (s *SecureNoticeService) ValidateSecurityConfiguration() error {
	return s.securityManager.ValidateConfiguration()
}

// EncryptExistingFiles 加密现有文件
func (s *SecureNoticeService) EncryptExistingFiles(directory string) error {
	if !s.securityManager.IsEncryptionEnabled() {
		return fmt.Errorf("加密功能未启用")
	}

	return s.securityManager.EncryptDirectory(directory)
}

// DecryptExistingFiles 解密现有文件
func (s *SecureNoticeService) DecryptExistingFiles(directory string) error {
	if !s.securityManager.IsEncryptionEnabled() {
		return fmt.Errorf("加密功能未启用")
	}

	return s.securityManager.DecryptDirectory(directory)
}

// GetFileEncryptionStatus 获取文件加密状态
func (s *SecureNoticeService) GetFileEncryptionStatus(directory string) (map[string]interface{}, error) {
	encryptedCount := 0
	unencryptedCount := 0
	totalSize := int64(0)
	encryptedSize := int64(0)

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		totalSize += info.Size()

		if s.IsEncryptedFile(path) {
			encryptedCount++
			encryptedSize += info.Size()
		} else {
			unencryptedCount++
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("扫描目录失败: %v", err)
	}

	return map[string]interface{}{
		"directory":          directory,
		"encrypted_files":    encryptedCount,
		"unencrypted_files":  unencryptedCount,
		"total_files":        encryptedCount + unencryptedCount,
		"total_size":         totalSize,
		"encrypted_size":     encryptedSize,
		"encryption_ratio":   float64(encryptedCount) / float64(encryptedCount+unencryptedCount) * 100,
		"encryption_enabled": s.securityManager.IsEncryptionEnabled(),
	}, nil
}

// ProcessAttachmentsAfterUploadSecure 上传后安全处理附件
func (s *SecureNoticeService) ProcessAttachmentsAfterUploadSecure() error {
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

	// 如果启用了加密，对新处理的附件进行加密
	if s.securityManager.IsEncryptionEnabled() {
		log.Printf("🔒 开始对附件进行加密...")
		if err := s.EncryptExistingFiles("uploads/extracted"); err != nil {
			log.Printf("附件加密失败: %v", err)
		} else {
			log.Printf("✅ 附件加密完成")
		}
	}

	return nil
}

// 继承原始服务的其他方法
func (s *SecureNoticeService) GetNoticeList(query *dao.NoticeListQuery) (*dao.NoticeListResult, error) {
	return s.noticeDAO.GetNoticeList(query)
}

func (s *SecureNoticeService) GetNoticeByID(id uint) (*model.PatentNotice, error) {
	return s.noticeDAO.GetNoticeByID(id)
}

func (s *SecureNoticeService) GetNoticeDetail(tongzhisbh string) (map[string]interface{}, error) {
	// 使用原始NoticeService的逻辑，但添加安全检查
	notice, err := s.noticeDAO.GetNoticeByTongzhisbh(tongzhisbh)
	if err != nil {
		return nil, err
	}

	// 获取详细信息
	detailInfo := s.parseDetailXMLInfo(notice)

	return map[string]interface{}{
		"notice":          notice,
		"detail_info":     detailInfo,
		"security_status": s.GetSecurityStatus(),
	}, nil
}

// parseDetailXMLInfo 安全解析详细XML信息
func (s *SecureNoticeService) parseDetailXMLInfo(notice *model.PatentNotice) map[string]interface{} {
	detailInfo := make(map[string]interface{})

	// 如果没有详细XML路径，返回空信息
	if notice.DetailXMLPath == "" {
		return detailInfo
	}

	// 安全读取XML文件
	xmlData, err := s.ReadXMLFileSecurely(notice.DetailXMLPath)
	if err != nil {
		log.Printf("安全读取XML文件失败: %v", err)
		return detailInfo
	}

	// 解析XML数据
	// 这里可以添加具体的XML解析逻辑
	detailInfo["xml_size"] = len(xmlData)
	detailInfo["is_encrypted"] = s.IsEncryptedFile(notice.DetailXMLPath)

	return detailInfo
}

// 继承其他必要的方法
func (s *SecureNoticeService) ScanAttachmentsByPattern(tongzhisbh string) (map[string]interface{}, error) {
	// 使用原始NoticeService的逻辑
	originalService := &NoticeService{
		db:        s.db,
		noticeDAO: s.noticeDAO,
		parser:    s.parser,
	}
	return originalService.ScanAttachmentsByPattern(tongzhisbh)
}

func (s *SecureNoticeService) SaveAttachmentRecords(tongzhisbh string, pdfFiles, tifFiles []map[string]interface{}) error {
	// 使用原始NoticeService的逻辑
	originalService := &NoticeService{
		db:        s.db,
		noticeDAO: s.noticeDAO,
		parser:    s.parser,
	}
	return originalService.SaveAttachmentRecords(tongzhisbh, pdfFiles, tifFiles)
}

// Shutdown 关闭安全服务
func (s *SecureNoticeService) Shutdown() {
	if s.securityManager != nil {
		s.securityManager.Shutdown()
	}
}

// IsEncryptedFile 检查文件是否为加密文件
func (s *SecureNoticeService) IsEncryptedFile(filePath string) bool {
	return s.securityManager.IsEncryptedFile(filePath)
}
