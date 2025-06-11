package service

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"

	"patent-api/api/dao"
	"patent-api/internal/model"
	"patent-api/utils"
)

// NoticeService 通知书服务层
type NoticeService struct {
	noticeDAO *dao.NoticeDAO
	db        *gorm.DB
}

// NewNoticeService 创建通知书服务
func NewNoticeService(db *gorm.DB) *NoticeService {
	return &NoticeService{
		noticeDAO: dao.NewNoticeDAO(db),
		db:        db,
	}
}

// UploadRequest 上传请求
type UploadRequest struct {
	File   multipart.File        `json:"-"`
	Header *multipart.FileHeader `json:"-"`
}

// UploadResult 上传结果
type UploadResult struct {
	Success     bool               `json:"success"`
	Message     string             `json:"message"`
	FileName    string             `json:"fileName"`
	FilePath    string             `json:"filePath"`
	ParseResult *utils.ParseResult `json:"parseResult,omitempty"`
}

// UploadZipFile 上传ZIP文件并解析
func (s *NoticeService) UploadZipFile(req *UploadRequest) (*UploadResult, error) {
	// 验证文件类型
	if !isZipFile(req.Header.Filename) {
		return &UploadResult{
			Success: false,
			Message: "只支持ZIP文件格式",
		}, nil
	}

	// 创建上传目录
	uploadDir := "uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, fmt.Errorf("创建上传目录失败: %v", err)
	}

	// 生成文件名
	fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), req.Header.Filename)
	filePath := filepath.Join(uploadDir, fileName)

	// 保存文件
	dst, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("创建文件失败: %v", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, req.File); err != nil {
		return nil, fmt.Errorf("保存文件失败: %v", err)
	}

	// 解析文件
	parser := utils.NewPatentParserUtil(s.db)
	extractDir := filepath.Join("uploads", "extracted", fmt.Sprintf("%d", time.Now().Unix()))
	parseResult, err := parser.ParseFromZipFile(filePath, extractDir)
	if err != nil {
		return &UploadResult{
			Success:  false,
			Message:  fmt.Sprintf("解析文件失败: %v", err),
			FileName: fileName,
			FilePath: filePath,
		}, nil
	}

	return &UploadResult{
		Success:     true,
		Message:     "文件上传并解析成功",
		FileName:    fileName,
		FilePath:    filePath,
		ParseResult: parseResult,
	}, nil
}

// GetNoticeList 获取通知书列表
func (s *NoticeService) GetNoticeList(query *dao.NoticeListQuery) (*dao.NoticeListResult, error) {
	// 设置默认分页参数
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}
	if query.PageSize > 100 {
		query.PageSize = 100
	}

	return s.noticeDAO.GetNoticeList(query)
}

// GetNoticeByID 根据ID获取通知书信息
func (s *NoticeService) GetNoticeByID(id uint) (*model.PatentNotice, error) {
	return s.noticeDAO.GetNoticeByID(id)
}

// GetNoticeDetail 获取通知书详情
func (s *NoticeService) GetNoticeDetail(id uint) (map[string]interface{}, error) {
	// 获取通知书基本信息
	notice, err := s.noticeDAO.GetNoticeByID(id)
	if err != nil {
		return nil, err
	}

	// 获取通知书附件
	attachments, err := s.noticeDAO.GetNoticeAttachments(notice.TONGZHISBH)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"notice":      notice,
		"attachments": attachments,
	}, nil
}

// GetNoticeStats 获取通知书统计信息
func (s *NoticeService) GetNoticeStats() (map[string]interface{}, error) {
	return s.noticeDAO.GetNoticeStats()
}

// GetExpiredNotices 获取即将到期的通知书
func (s *NoticeService) GetExpiredNotices(days int) (interface{}, error) {
	if days <= 0 {
		days = 7 // 默认7天
	}

	notices, err := s.noticeDAO.GetExpiredNotices(days)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"notices": notices,
		"count":   len(notices),
		"days":    days,
	}, nil
}

// UpdateNoticeStatus 更新通知书状态
func (s *NoticeService) UpdateNoticeStatus(id uint, status string) error {
	// 验证状态值
	validStatuses := []string{"待处理", "处理中", "已完成", "已取消"}
	isValid := false
	for _, validStatus := range validStatuses {
		if status == validStatus {
			isValid = true
			break
		}
	}

	if !isValid {
		return fmt.Errorf("无效的状态值: %s", status)
	}

	return s.noticeDAO.UpdateNoticeStatus(id, status)
}

// DeleteNotice 删除通知书
func (s *NoticeService) DeleteNotice(id uint) error {
	// 检查通知书是否存在
	_, err := s.noticeDAO.GetNoticeByID(id)
	if err != nil {
		return err
	}

	return s.noticeDAO.DeleteNotice(id)
}

// GetNoticePreview 获取通知书预览信息
func (s *NoticeService) GetNoticePreview(id uint) (map[string]interface{}, error) {
	notice, err := s.noticeDAO.GetNoticeByID(id)
	if err != nil {
		return nil, err
	}

	// 获取通知书附件，包含TIF文件路径信息
	attachments, err := s.noticeDAO.GetNoticeAttachments(notice.TONGZHISBH)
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
