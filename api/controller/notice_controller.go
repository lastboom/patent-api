package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"patent-api/api/dao"
	"patent-api/api/service"
	"patent-api/internal/model"

	"golang.org/x/image/tiff"
	"gorm.io/gorm"
)

// NoticeController 通知书控制器
type NoticeController struct {
	BaseController
	noticeService *service.NoticeService
}

// NewNoticeController 创建通知书控制器
func NewNoticeController(db *gorm.DB) *NoticeController {
	return &NoticeController{
		noticeService: service.NewNoticeService(db),
	}
}

// UploadZip 上传ZIP文件
func (c *NoticeController) UploadZip(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 解析文件上传 - 调整到2GB限制
	err := r.ParseMultipartForm(2048 << 20) // 2GB (2048MB)
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}
	defer file.Close()

	// 调用服务层
	result, err := c.noticeService.UploadZipFile(file, header)
	if err != nil {
		c.HandleError(w, err, "上传文件失败")
		return
	}

	c.HandleSuccess(w, result)
}

// GetNoticeList 获取通知书列表
func (c *NoticeController) GetNoticeList(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET", "POST"}) {
		return
	}

	// 解析查询参数
	query := &dao.NoticeListQuery{}
	pageParams := c.ParsePageParams(r)
	query.Page = pageParams.Page
	query.PageSize = pageParams.PageSize

	if r.Method == "POST" {
		// POST请求，从JSON中解析参数
		if err := c.ParseJSON(r, query); err != nil {
			c.HandleValidationError(w, err)
			return
		}
	} else {
		// GET请求，从URL参数中解析
		query.Keyword = c.GetParam(r, "keyword")
		query.ShenqingBH = c.GetParam(r, "shenqingBH")
		query.Tongzhismc = c.GetParam(r, "tongzhismc")

		// 解析日期参数
		if startDateStr := c.GetParam(r, "startDate"); startDateStr != "" {
			if startDate, err := time.Parse("2006-01-02T15:04:05.000Z", startDateStr); err == nil {
				query.StartDate = &startDate
			} else if startDate, err := time.Parse("2006-01-02", startDateStr); err == nil {
				query.StartDate = &startDate
			}
		}
		if endDateStr := c.GetParam(r, "endDate"); endDateStr != "" {
			if endDate, err := time.Parse("2006-01-02T15:04:05.000Z", endDateStr); err == nil {
				query.EndDate = &endDate
			} else if endDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
				query.EndDate = &endDate
			}
		}
	}

	// 调用服务层
	result, err := c.noticeService.GetNoticeList(query)
	if err != nil {
		c.HandleError(w, err, "获取通知书列表失败")
		return
	}

	c.HandlePageSuccess(w, result.List, result.Total, query.Page, query.PageSize)
}

// GetNoticeListWithDetails 获取通知书列表（包含详细信息、附件、XML信息，英文字段）
func (c *NoticeController) GetNoticeListWithDetails(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET", "POST"}) {
		return
	}

	// 解析查询参数
	query := &dao.NoticeListQuery{}
	pageParams := c.ParsePageParams(r)
	query.Page = pageParams.Page
	query.PageSize = pageParams.PageSize

	if r.Method == "POST" {
		// POST请求，从JSON中解析参数
		if err := c.ParseJSON(r, query); err != nil {
			c.HandleValidationError(w, err)
			return
		}
	} else {
		// GET请求，从URL参数中解析
		query.Keyword = c.GetParam(r, "keyword")
		query.ShenqingBH = c.GetParam(r, "shenqingBH")
		query.Tongzhismc = c.GetParam(r, "tongzhismc")
		query.Status = c.GetParam(r, "status")

		// 解析发文日期参数
		if startDateStr := c.GetParam(r, "startDate"); startDateStr != "" {
			if startDate, err := time.Parse("2006-01-02T15:04:05.000Z", startDateStr); err == nil {
				query.StartDate = &startDate
			} else if startDate, err := time.Parse("2006-01-02", startDateStr); err == nil {
				query.StartDate = &startDate
			}
		}
		if endDateStr := c.GetParam(r, "endDate"); endDateStr != "" {
			if endDate, err := time.Parse("2006-01-02T15:04:05.000Z", endDateStr); err == nil {
				query.EndDate = &endDate
			} else if endDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
				query.EndDate = &endDate
			}
		}

		// 解析申请日期参数
		if applicationStartDateStr := c.GetParam(r, "applicationStartDate"); applicationStartDateStr != "" {
			if applicationStartDate, err := time.Parse("2006-01-02T15:04:05.000Z", applicationStartDateStr); err == nil {
				query.ApplicationStartDate = &applicationStartDate
			} else if applicationStartDate, err := time.Parse("2006-01-02", applicationStartDateStr); err == nil {
				query.ApplicationStartDate = &applicationStartDate
			}
		}
		if applicationEndDateStr := c.GetParam(r, "applicationEndDate"); applicationEndDateStr != "" {
			if applicationEndDate, err := time.Parse("2006-01-02T15:04:05.000Z", applicationEndDateStr); err == nil {
				query.ApplicationEndDate = &applicationEndDate
			} else if applicationEndDate, err := time.Parse("2006-01-02", applicationEndDateStr); err == nil {
				query.ApplicationEndDate = &applicationEndDate
			}
		}

		// 解析答复日期参数
		if replyStartDateStr := c.GetParam(r, "replyStartDate"); replyStartDateStr != "" {
			if replyStartDate, err := time.Parse("2006-01-02T15:04:05.000Z", replyStartDateStr); err == nil {
				query.ReplyStartDate = &replyStartDate
			} else if replyStartDate, err := time.Parse("2006-01-02", replyStartDateStr); err == nil {
				query.ReplyStartDate = &replyStartDate
			}
		}
		if replyEndDateStr := c.GetParam(r, "replyEndDate"); replyEndDateStr != "" {
			if replyEndDate, err := time.Parse("2006-01-02T15:04:05.000Z", replyEndDateStr); err == nil {
				query.ReplyEndDate = &replyEndDate
			} else if replyEndDate, err := time.Parse("2006-01-02", replyEndDateStr); err == nil {
				query.ReplyEndDate = &replyEndDate
			}
		}
	}

	// 调用服务层
	result, err := c.noticeService.GetNoticeListWithDetails(query)
	if err != nil {
		c.HandleError(w, err, "获取通知书列表失败")
		return
	}

	c.HandlePageSuccess(w, result.List, result.Total, query.Page, query.PageSize)
}

// GetNoticeDetail 获取通知书详情
func (c *NoticeController) GetNoticeDetail(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 获取ID参数
	idStr, err := c.GetRequiredParam(r, "id")
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 调用服务层获取详情
	result, err := c.noticeService.GetNoticeDetailByID(uint(id))
	if err != nil {
		c.HandleError(w, err, "获取通知书详情失败")
		return
	}

	// 获取通知书信息
	notice, ok := result["notice"].(*model.PatentNotice)
	if !ok {
		c.HandleError(w, fmt.Errorf("通知书信息格式错误"), "通知书信息格式错误")
		return
	}

	// 获取附件信息
	attachments, ok := result["attachments"].([]model.PatentAttachment)
	if !ok {
		attachments = []model.PatentAttachment{}
	}

	// 转换为英文字段映射
	noticeData := map[string]interface{}{
		"id":                 notice.ID,
		"notice_number":      notice.TONGZHISBH,
		"notice_type":        notice.TONGZHISMC,
		"invention_title":    notice.FAMINGMC,
		"application_number": notice.SHENQINGBH,
		"issue_date":         notice.FAWENRQ,
		"reply_date":         notice.DAFURQ,
		"status":             notice.ZHUANGTAI,
		"created_at":         notice.CreatedAt,
		"updated_at":         notice.UpdatedAt,
		"tongzhisid":         notice.TONGZHISID,

		// 文件路径信息
		"list_xml_path":   notice.ListXMLPath,
		"detail_xml_path": notice.DetailXMLPath,
		"zip_file_path":   notice.ZipFilePath,
	}

	// 转换附件信息
	attachmentData := []map[string]interface{}{}
	for _, attachment := range attachments {
		attachmentData = append(attachmentData, map[string]interface{}{
			"id":            attachment.ID,
			"file_number":   attachment.FUJIANBH,
			"file_name":     attachment.FUJIANMC,
			"file_type":     attachment.FUJIANLX,
			"file_size":     attachment.FUJIANDX,
			"document_type": attachment.WENJIANLX,
			"file_path":     attachment.FilePath,
			"relative_path": attachment.RelativePath,
			"file_exists":   attachment.FileExists,
			"created_at":    attachment.CreatedAt,
		})
	}

	// 返回英文字段映射的数据
	response := map[string]interface{}{
		"notice":      noticeData,
		"attachments": attachmentData,
		"total":       len(attachments),
	}

	c.HandleSuccess(w, response)
}

// GetNoticeStats 获取通知书统计信息
func (c *NoticeController) GetNoticeStats(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 调用服务层
	result, err := c.noticeService.GetNoticeStats()
	if err != nil {
		c.HandleError(w, err, "获取统计信息失败")
		return
	}

	c.HandleSuccess(w, result)
}

// GetExpiredNotices 获取即将到期的通知书
func (c *NoticeController) GetExpiredNotices(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 获取天数参数
	days := c.GetIntParam(r, "days", 7)

	// 调用服务层
	result, err := c.noticeService.GetExpiredNotices(days)
	if err != nil {
		c.HandleError(w, err, "获取即将到期通知书失败")
		return
	}

	c.HandleSuccess(w, result)
}

// GetExpiredNoticesStats 获取即将到期的通知书统计（分类统计）
func (c *NoticeController) GetExpiredNoticesStats(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 调用服务层
	result, err := c.noticeService.GetExpiredNoticesStats()
	if err != nil {
		c.HandleError(w, err, "获取即将到期通知书统计失败")
		return
	}

	c.HandleSuccess(w, result)
}

// UpdateNoticeStatus 更新通知书状态
func (c *NoticeController) UpdateNoticeStatus(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 解析请求参数
	var req struct {
		ID     uint   `json:"id"`
		Status string `json:"status"`
	}

	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需参数
	if err := c.ValidateRequired(map[string]interface{}{
		"id":     req.ID,
		"status": strings.TrimSpace(req.Status),
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 调用服务层
	if err := c.noticeService.UpdateNoticeStatusByID(req.ID, req.Status); err != nil {
		c.HandleError(w, err, "更新通知书状态失败")
		return
	}

	c.HandleSuccessWithMessage(w, "状态更新成功", nil)
}

// DeleteNotice 删除通知书
func (c *NoticeController) DeleteNotice(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 解析请求参数
	var req struct {
		ID uint `json:"id"`
	}

	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需参数
	if err := c.ValidateRequired(map[string]interface{}{
		"id": req.ID,
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 调用服务层
	if err := c.noticeService.DeleteNoticeByID(req.ID); err != nil {
		c.HandleError(w, err, "删除通知书失败")
		return
	}

	c.HandleSuccessWithMessage(w, "删除成功", nil)
}

// BatchUpdateStatus 批量更新通知书状态
func (c *NoticeController) BatchUpdateStatus(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 解析请求参数
	var req struct {
		IDs    []uint `json:"ids"`
		Status string `json:"status"`
		Remark string `json:"remark"`
	}

	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需参数
	if err := c.ValidateRequired(map[string]interface{}{
		"ids":    req.IDs,
		"status": strings.TrimSpace(req.Status),
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	if len(req.IDs) == 0 {
		c.HandleValidationError(w, fmt.Errorf("ID列表不能为空"))
		return
	}

	// 调用服务层
	if err := c.noticeService.BatchUpdateStatus(req.IDs, req.Status); err != nil {
		c.HandleError(w, err, "批量更新状态失败")
		return
	}

	c.HandleSuccessWithMessage(w, fmt.Sprintf("成功更新 %d 条记录的状态", len(req.IDs)), nil)
}

// BatchDeleteNotice 批量删除通知书
func (c *NoticeController) BatchDeleteNotice(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 解析请求参数
	var req struct {
		IDs []uint `json:"ids"`
	}

	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需参数
	if err := c.ValidateRequired(map[string]interface{}{
		"ids": req.IDs,
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	if len(req.IDs) == 0 {
		c.HandleValidationError(w, fmt.Errorf("ID列表不能为空"))
		return
	}

	// 调用服务层
	if err := c.noticeService.BatchDeleteNotice(req.IDs); err != nil {
		c.HandleError(w, err, "批量删除失败")
		return
	}

	c.HandleSuccessWithMessage(w, fmt.Sprintf("成功删除 %d 条记录", len(req.IDs)), nil)
}

// BatchProcessNotice 批量处理通知书
func (c *NoticeController) BatchProcessNotice(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	// 解析请求参数
	var req struct {
		IDs []uint `json:"ids"`
	}

	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 验证必需参数
	if err := c.ValidateRequired(map[string]interface{}{
		"ids": req.IDs,
	}); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	if len(req.IDs) == 0 {
		c.HandleValidationError(w, fmt.Errorf("ID列表不能为空"))
		return
	}

	// 调用服务层
	if err := c.noticeService.BatchProcessNotice(req.IDs); err != nil {
		c.HandleError(w, err, "批量处理失败")
		return
	}

	c.HandleSuccessWithMessage(w, fmt.Sprintf("成功处理 %d 条记录", len(req.IDs)), nil)
}

// GetNoticePreview 获取通知书预览信息
func (c *NoticeController) GetNoticePreview(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 获取ID参数
	idStr, err := c.GetRequiredParam(r, "id")
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 获取通知书详情，其中包含附件信息
	detailResult, err := c.noticeService.GetNoticeDetailByID(uint(id))
	if err != nil {
		c.HandleError(w, err, "获取通知书信息失败")
		return
	}

	imageFiles := []map[string]interface{}{}
	pdfFiles := []map[string]interface{}{}
	otherFiles := []map[string]interface{}{}

	// 从数据库获取的附件信息
	if attachments, ok := detailResult["attachments"].([]model.PatentAttachment); ok {
		for _, attachment := range attachments {
			// 检查文件是否存在
			filePath := attachment.FilePath
			if filePath == "" {
				filePath = attachment.RelativePath
			}

			if filePath != "" {
				if info, err := os.Stat(filePath); err == nil {
					fileInfo := map[string]interface{}{
						"name": attachment.FUJIANMC,
						"path": filePath,
						"size": info.Size(),
						"type": attachment.FUJIANLX,
					}

					// 根据文件类型分类 - 修复文件类型检查逻辑
					ext := strings.ToLower(attachment.FUJIANLX)
					fileName := strings.ToLower(attachment.FUJIANMC)

					// 优先使用文件扩展名判断，如果FUJIANLX字段不包含点号，则从文件名提取
					if !strings.Contains(ext, ".") && strings.Contains(fileName, ".") {
						ext = filepath.Ext(fileName)
					}

					switch ext {
					case ".pdf", "pdf":
						pdfFiles = append(pdfFiles, fileInfo)
					case ".tif", ".tiff", "tif", "tiff", ".jpg", ".jpeg", "jpg", "jpeg", ".png", "png", ".gif", "gif", ".bmp", "bmp":
						imageFiles = append(imageFiles, fileInfo)
					default:
						otherFiles = append(otherFiles, fileInfo)
					}
				}
			}
		}
	}

	// 构建默认图片路径用于兜底
	notice, _ := detailResult["notice"].(*model.PatentNotice)
	imagePath := ""
	if notice != nil {
		imagePath = fmt.Sprintf("/tmp/patent_test/%s/%s/%s/000001.tif", notice.TONGZHISBH, notice.TONGZHISBH, notice.TONGZHISBH)
	}

	result := map[string]interface{}{
		"imageFiles": imageFiles,
		"pdfFiles":   pdfFiles,
		"otherFiles": otherFiles,
		"totalFiles": len(imageFiles) + len(pdfFiles) + len(otherFiles),
		"imagePath":  imagePath,
		"version":    "database-based-v2",
	}

	c.HandleSuccess(w, result)
}

// GetNoticePreviewNew 获取通知书预览信息（新版本）
func (c *NoticeController) GetNoticePreviewNew(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 获取ID参数
	idStr, err := c.GetRequiredParam(r, "id")
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 调用服务层
	result, err := c.noticeService.GetNoticePreviewNew(uint(id))
	if err != nil {
		c.HandleError(w, err, "获取通知书预览信息失败")
		return
	}

	c.HandleSuccess(w, result)
}

// ServeFile 提供文件访问服务
func (c *NoticeController) ServeFile(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 获取文件路径参数
	filePath := c.GetParam(r, "path")
	if filePath == "" {
		c.HandleValidationError(w, fmt.Errorf("文件路径不能为空"))
		return
	}

	// 获取转换格式参数（可选）
	convertTo := c.GetParam(r, "convert")

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.NotFound(w, r)
		return
	}

	// 获取文件扩展名
	ext := strings.ToLower(filepath.Ext(filePath))

	// 处理TIF文件转换
	if ext == ".tif" || ext == ".tiff" {
		if convertTo == "png" || convertTo == "jpeg" || convertTo == "" {
			c.serveTIFAsImage(w, r, filePath, convertTo)
			return
		}
	}

	// 处理PDF文件
	if ext == ".pdf" {
		c.servePDFFile(w, r, filePath)
		return
	}

	// 其他文件直接提供
	c.serveStaticFile(w, r, filePath)
}

// serveTIFAsImage 将TIF文件转换为浏览器支持的图像格式
func (c *NoticeController) serveTIFAsImage(w http.ResponseWriter, r *http.Request, filePath string, format string) {
	// 读取TIF文件
	file, err := os.Open(filePath)
	if err != nil {
		c.HandleError(w, err, "打开TIF文件失败")
		return
	}
	defer file.Close()

	// 解码TIF图像
	img, err := tiff.Decode(file)
	if err != nil {
		c.HandleError(w, err, "解码TIF文件失败")
		return
	}

	// 创建输出缓冲区
	var buf bytes.Buffer

	// 根据请求的格式进行编码
	switch format {
	case "jpeg", "jpg":
		w.Header().Set("Content-Type", "image/jpeg")
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90})
	default: // 默认转换为PNG
		w.Header().Set("Content-Type", "image/png")
		err = png.Encode(&buf, img)
	}

	if err != nil {
		c.HandleError(w, err, "图像编码失败")
		return
	}

	// 设置缓存头
	w.Header().Set("Cache-Control", "public, max-age=86400") // 缓存1天
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))

	// 写入响应
	_, err = io.Copy(w, &buf)
	if err != nil {
		c.HandleError(w, err, "响应写入失败")
		return
	}
}

// servePDFFile 提供PDF文件服务
func (c *NoticeController) servePDFFile(w http.ResponseWriter, r *http.Request, filePath string) {
	file, err := os.Open(filePath)
	if err != nil {
		c.HandleError(w, err, "打开PDF文件失败")
		return
	}
	defer file.Close()

	// 获取文件信息
	stat, err := file.Stat()
	if err != nil {
		c.HandleError(w, err, "获取文件信息失败")
		return
	}

	// 设置响应头
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Length", strconv.FormatInt(stat.Size(), 10))
	w.Header().Set("Cache-Control", "public, max-age=86400") // 缓存1天

	// 支持PDF在浏览器中内联显示
	disposition := c.GetParam(r, "disposition")
	if disposition == "attachment" {
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filepath.Base(filePath)))
	} else {
		w.Header().Set("Content-Disposition", "inline")
	}

	// 复制文件内容到响应
	_, err = io.Copy(w, file)
	if err != nil {
		c.HandleError(w, err, "文件传输失败")
		return
	}
}

// serveStaticFile 提供静态文件服务
func (c *NoticeController) serveStaticFile(w http.ResponseWriter, r *http.Request, filePath string) {
	file, err := os.Open(filePath)
	if err != nil {
		c.HandleError(w, err, "打开文件失败")
		return
	}
	defer file.Close()

	// 获取文件信息
	stat, err := file.Stat()
	if err != nil {
		c.HandleError(w, err, "获取文件信息失败")
		return
	}

	// 设置内容类型
	ext := strings.ToLower(filepath.Ext(filePath))
	contentType := c.getContentType(ext)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.FormatInt(stat.Size(), 10))
	w.Header().Set("Cache-Control", "public, max-age=86400") // 缓存1天

	// 复制文件内容到响应
	_, err = io.Copy(w, file)
	if err != nil {
		c.HandleError(w, err, "文件传输失败")
		return
	}
}

// getContentType 根据文件扩展名获取内容类型
func (c *NoticeController) getContentType(ext string) string {
	contentTypes := map[string]string{
		".pdf":  "application/pdf",
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".gif":  "image/gif",
		".tif":  "image/tiff",
		".tiff": "image/tiff",
		".bmp":  "image/bmp",
		".txt":  "text/plain",
		".xml":  "application/xml",
		".json": "application/json",
		".zip":  "application/zip",
	}

	if contentType, exists := contentTypes[ext]; exists {
		return contentType
	}
	return "application/octet-stream"
}

// GetFilePreview 获取文件预览信息（增强版）
func (c *NoticeController) GetFilePreview(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 获取ID参数
	idStr, err := c.GetRequiredParam(r, "id")
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HandleValidationError(w, err)
		return
	}

	// 调用服务层获取附件信息
	result, err := c.noticeService.GetNoticePreviewNew(uint(id))
	if err != nil {
		c.HandleError(w, err, "获取通知书预览信息失败")
		return
	}

	// 增强预览信息，添加可预览的URL
	if imageFiles, exists := result["imageFiles"].([]map[string]interface{}); exists {
		for i, file := range imageFiles {
			if filePath, ok := file["path"].(string); ok {
				// 为TIF文件添加预览URL
				if strings.HasSuffix(strings.ToLower(filePath), ".tif") {
					imageFiles[i]["previewUrl"] = fmt.Sprintf("/api/files/serve?path=%s&convert=png", filePath)
					imageFiles[i]["downloadUrl"] = fmt.Sprintf("/api/files/serve?path=%s", filePath)
				} else {
					imageFiles[i]["previewUrl"] = fmt.Sprintf("/api/files/serve?path=%s", filePath)
					imageFiles[i]["downloadUrl"] = fmt.Sprintf("/api/files/serve?path=%s&disposition=attachment", filePath)
				}
			}
		}
	}

	if pdfFiles, exists := result["pdfFiles"].([]map[string]interface{}); exists {
		for i, file := range pdfFiles {
			if filePath, ok := file["path"].(string); ok {
				// 为PDF文件添加预览URL
				pdfFiles[i]["previewUrl"] = fmt.Sprintf("/api/files/serve?path=%s", filePath)
				pdfFiles[i]["downloadUrl"] = fmt.Sprintf("/api/files/serve?path=%s&disposition=attachment", filePath)
			}
		}
	}

	c.HandleSuccess(w, result)
}

// GetNoticesWithFeeReminders 获取有费用提醒的通知书列表
func (c *NoticeController) GetNoticesWithFeeReminders(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	query := &dao.NoticeListQuery{
		Page:     1,
		PageSize: 20,
	}

	// 解析查询参数
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			query.Page = page
		}
	}

	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil && pageSize > 0 {
			query.PageSize = pageSize
		}
	}

	query.Keyword = r.URL.Query().Get("keyword")
	query.ShenqingBH = r.URL.Query().Get("shenqingbh")
	query.Tongzhismc = r.URL.Query().Get("tongzhismc")

	// 解析日期参数
	if startDateStr := r.URL.Query().Get("start_date"); startDateStr != "" {
		if startDate, err := time.Parse("2006-01-02", startDateStr); err == nil {
			query.StartDate = &startDate
		}
	}

	if endDateStr := r.URL.Query().Get("end_date"); endDateStr != "" {
		if endDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
			query.EndDate = &endDate
		}
	}

	result, err := c.noticeService.GetNoticesWithFeeReminders(query)
	if err != nil {
		c.HandleError(w, err, "获取带费用提醒的通知书列表失败")
		return
	}

	c.HandleSuccess(w, result)
}

// GetUpcomingFeeReminders 获取即将到期的费用提醒
func (c *NoticeController) GetUpcomingFeeReminders(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	days := 7 // 默认7天
	if daysStr := r.URL.Query().Get("days"); daysStr != "" {
		if d, err := strconv.Atoi(daysStr); err == nil && d > 0 {
			days = d
		}
	}

	result, err := c.noticeService.GetUpcomingFeeReminders(days)
	if err != nil {
		c.HandleError(w, err, "获取即将到期的费用提醒失败")
		return
	}

	c.HandleSuccess(w, result)
}

// UpdateFeeReminderInfo 更新费用提醒信息
func (c *NoticeController) UpdateFeeReminderInfo(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req struct {
		NoticeID     uint   `json:"notice_id"`
		ReminderDate string `json:"reminder_date"`
		ReminderType string `json:"reminder_type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	if req.NoticeID == 0 {
		c.HandleValidationError(w, fmt.Errorf("通知书ID不能为空"))
		return
	}

	var reminderDate *time.Time
	if req.ReminderDate != "" {
		if parsedDate, err := time.Parse("2006-01-02", req.ReminderDate); err == nil {
			reminderDate = &parsedDate
		} else {
			c.HandleValidationError(w, fmt.Errorf("日期格式错误: %v", err))
			return
		}
	}

	err := c.noticeService.UpdateFeeReminderInfo(req.NoticeID, reminderDate, req.ReminderType)
	if err != nil {
		c.HandleError(w, err, "更新费用提醒信息失败")
		return
	}

	c.HandleSuccess(w, nil)
}

// GetFeeReminderStats 获取费用提醒统计信息
func (c *NoticeController) GetFeeReminderStats(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	result, err := c.noticeService.GetFeeReminderStats()
	if err != nil {
		c.HandleError(w, err, "获取费用提醒统计信息失败")
		return
	}

	c.HandleSuccess(w, result)
}

// BatchUpdateFeeReminders 批量更新费用提醒信息
func (c *NoticeController) BatchUpdateFeeReminders(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	err := c.noticeService.BatchUpdateFeeReminders()
	if err != nil {
		c.HandleError(w, err, "批量更新费用提醒信息失败")
		return
	}

	c.HandleSuccess(w, map[string]string{"message": "批量更新费用提醒信息成功"})
}

// UpdateNextFeeDueDays 更新距离下一个缴费日天数
func (c *NoticeController) UpdateNextFeeDueDays(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var req struct {
		NoticeID       uint `json:"notice_id"`
		NextFeeDueDays int  `json:"next_fee_due_days"`
	}

	if err := c.ParseJSON(r, &req); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	err := c.noticeService.UpdateNextFeeDueDays(req.NoticeID, req.NextFeeDueDays)
	if err != nil {
		c.HandleError(w, err, "更新失败")
		return
	}

	c.HandleSuccess(w, map[string]string{"message": "更新成功"})
}

// BatchUpdateNextFeeDueDays 批量更新距离下一个缴费日天数
func (c *NoticeController) BatchUpdateNextFeeDueDays(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	err := c.noticeService.BatchUpdateNextFeeDueDays()
	if err != nil {
		c.HandleError(w, err, "批量更新失败")
		return
	}

	c.HandleSuccess(w, map[string]string{"message": "批量更新成功"})
}
