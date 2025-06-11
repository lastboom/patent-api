package controller

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"patent-api/api/dao"
	"patent-api/api/service"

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

	// 解析文件上传
	err := r.ParseMultipartForm(32 << 20) // 32MB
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
	req := &service.UploadRequest{
		File:   file,
		Header: header,
	}

	result, err := c.noticeService.UploadZipFile(req)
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
			if startDate, err := time.Parse("2006-01-02", startDateStr); err == nil {
				query.StartDate = &startDate
			}
		}
		if endDateStr := c.GetParam(r, "endDate"); endDateStr != "" {
			if endDate, err := time.Parse("2006-01-02", endDateStr); err == nil {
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

	// 调用服务层
	result, err := c.noticeService.GetNoticeDetail(uint(id))
	if err != nil {
		c.HandleError(w, err, "获取通知书详情失败")
		return
	}

	c.HandleSuccess(w, result)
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
	if err := c.noticeService.UpdateNoticeStatus(req.ID, req.Status); err != nil {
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
	if err := c.noticeService.DeleteNotice(req.ID); err != nil {
		c.HandleError(w, err, "删除通知书失败")
		return
	}

	c.HandleSuccessWithMessage(w, "删除成功", nil)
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

	// 获取通知书信息并构建图片路径
	notice, err := c.noticeService.GetNoticeByID(uint(id))
	if err != nil {
		c.HandleError(w, err, "获取通知书信息失败")
		return
	}

	// 构建图片文件路径
	imagePath := fmt.Sprintf("/tmp/patent_test/%s/%s/%s/000001.tif", notice.TONGZHISBH, notice.TONGZHISBH, notice.TONGZHISBH)

	imageFiles := []map[string]interface{}{}

	// 检查文件是否存在
	if info, err := os.Stat(imagePath); err == nil {
		imageFiles = append(imageFiles, map[string]interface{}{
			"name": "000001.tif",
			"path": imagePath,
			"size": info.Size(),
			"type": ".tif",
		})
	}

	result := map[string]interface{}{
		"imageFiles": imageFiles,
		"pdfFiles":   []map[string]interface{}{},
		"otherFiles": []map[string]interface{}{},
		"totalFiles": 1,
		"imagePath":  imagePath,
		"version":    "controller-direct",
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
