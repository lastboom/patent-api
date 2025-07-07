package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"patent-api/api/service"

	"gorm.io/gorm"
)

// SecureNoticeController 安全通知书控制器
type SecureNoticeController struct {
	BaseController
	secureNoticeService *service.SecureNoticeService
}

// NewSecureNoticeController 创建安全通知书控制器
func NewSecureNoticeController(db *gorm.DB) *SecureNoticeController {
	return &SecureNoticeController{
		secureNoticeService: service.NewSecureNoticeService(db),
	}
}

// UploadZipSecure 安全上传ZIP文件
func (c *SecureNoticeController) UploadZipSecure(w http.ResponseWriter, r *http.Request) {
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

	// 调用安全服务层
	result, err := c.secureNoticeService.UploadZipFile(file, header)
	if err != nil {
		c.HandleError(w, err, "安全上传文件失败")
		return
	}

	// 添加安全状态信息
	resultWithSecurity := map[string]interface{}{
		"upload_result":   result,
		"security_status": c.secureNoticeService.GetSecurityStatus(),
	}

	c.HandleSuccess(w, resultWithSecurity)
}

// GetNoticePreviewSecure 安全获取通知书预览信息
func (c *SecureNoticeController) GetNoticePreviewSecure(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	// 获取ID参数
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		c.HandleValidationError(w, fmt.Errorf("ID参数不能为空"))
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.HandleValidationError(w, fmt.Errorf("ID参数格式错误"))
		return
	}

	// 调用安全服务层
	result, err := c.secureNoticeService.GetNoticePreviewSecure(uint(id))
	if err != nil {
		c.HandleError(w, err, "获取通知书预览失败")
		return
	}

	c.HandleSuccess(w, result)
}

// GetSecurityStatus 获取安全状态
func (c *SecureNoticeController) GetSecurityStatus(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	status := c.secureNoticeService.GetSecurityStatus()
	c.HandleSuccess(w, status)
}

// GetDeviceInfo 获取设备信息
func (c *SecureNoticeController) GetDeviceInfo(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	deviceInfo := c.secureNoticeService.GetDeviceInfo()
	c.HandleSuccess(w, deviceInfo)
}

// RefreshSecurityKey 刷新安全密钥
func (c *SecureNoticeController) RefreshSecurityKey(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	err := c.secureNoticeService.RefreshSecurityKey()
	if err != nil {
		c.HandleError(w, err, "刷新安全密钥失败")
		return
	}

	result := map[string]interface{}{
		"success":         true,
		"message":         "安全密钥刷新成功",
		"security_status": c.secureNoticeService.GetSecurityStatus(),
	}

	c.HandleSuccess(w, result)
}

// ValidateSecurityConfiguration 验证安全配置
func (c *SecureNoticeController) ValidateSecurityConfiguration(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	err := c.secureNoticeService.ValidateSecurityConfiguration()
	if err != nil {
		c.HandleError(w, err, "安全配置验证失败")
		return
	}

	result := map[string]interface{}{
		"success":         true,
		"message":         "安全配置验证通过",
		"security_status": c.secureNoticeService.GetSecurityStatus(),
	}

	c.HandleSuccess(w, result)
}

// EncryptFiles 加密指定目录的文件
func (c *SecureNoticeController) EncryptFiles(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var request struct {
		Directory string `json:"directory"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	if request.Directory == "" {
		c.HandleValidationError(w, fmt.Errorf("目录参数不能为空"))
		return
	}

	err := c.secureNoticeService.EncryptExistingFiles(request.Directory)
	if err != nil {
		c.HandleError(w, err, "文件加密失败")
		return
	}

	// 获取加密状态
	status, err := c.secureNoticeService.GetFileEncryptionStatus(request.Directory)
	if err != nil {
		status = map[string]interface{}{
			"error": err.Error(),
		}
	}

	result := map[string]interface{}{
		"success":           true,
		"message":           "文件加密成功",
		"encryption_status": status,
	}

	c.HandleSuccess(w, result)
}

// DecryptFiles 解密指定目录的文件
func (c *SecureNoticeController) DecryptFiles(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var request struct {
		Directory string `json:"directory"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	if request.Directory == "" {
		c.HandleValidationError(w, fmt.Errorf("目录参数不能为空"))
		return
	}

	err := c.secureNoticeService.DecryptExistingFiles(request.Directory)
	if err != nil {
		c.HandleError(w, err, "文件解密失败")
		return
	}

	// 获取加密状态
	status, err := c.secureNoticeService.GetFileEncryptionStatus(request.Directory)
	if err != nil {
		status = map[string]interface{}{
			"error": err.Error(),
		}
	}

	result := map[string]interface{}{
		"success":           true,
		"message":           "文件解密成功",
		"encryption_status": status,
	}

	c.HandleSuccess(w, result)
}

// GetFileEncryptionStatus 获取文件加密状态
func (c *SecureNoticeController) GetFileEncryptionStatus(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"GET"}) {
		return
	}

	directory := r.URL.Query().Get("directory")
	if directory == "" {
		directory = "uploads/extracted" // 默认目录
	}

	status, err := c.secureNoticeService.GetFileEncryptionStatus(directory)
	if err != nil {
		c.HandleError(w, err, "获取文件加密状态失败")
		return
	}

	c.HandleSuccess(w, status)
}

// ProcessAttachmentsSecure 安全处理附件
func (c *SecureNoticeController) ProcessAttachmentsSecure(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	err := c.secureNoticeService.ProcessAttachmentsAfterUploadSecure()
	if err != nil {
		c.HandleError(w, err, "安全处理附件失败")
		return
	}

	result := map[string]interface{}{
		"success":         true,
		"message":         "附件安全处理完成",
		"security_status": c.secureNoticeService.GetSecurityStatus(),
	}

	c.HandleSuccess(w, result)
}

// GetSecureFilePath 获取安全文件路径（用于预览）
func (c *SecureNoticeController) GetSecureFilePath(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var request struct {
		FilePath string `json:"file_path"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	if request.FilePath == "" {
		c.HandleValidationError(w, fmt.Errorf("文件路径不能为空"))
		return
	}

	securePath, isTemp, err := c.secureNoticeService.GetSecureFilePath(request.FilePath)
	if err != nil {
		c.HandleError(w, err, "获取安全文件路径失败")
		return
	}

	result := map[string]interface{}{
		"secure_path":   securePath,
		"is_temp":       isTemp,
		"original_path": request.FilePath,
	}

	c.HandleSuccess(w, result)
}

// CleanupTempFile 清理临时文件
func (c *SecureNoticeController) CleanupTempFile(w http.ResponseWriter, r *http.Request) {
	if !c.CheckMethod(w, r, []string{"POST"}) {
		return
	}

	var request struct {
		TempPath string `json:"temp_path"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		c.HandleValidationError(w, err)
		return
	}

	err := c.secureNoticeService.CleanupTempFile(request.TempPath)
	if err != nil {
		c.HandleError(w, err, "清理临时文件失败")
		return
	}

	result := map[string]interface{}{
		"success": true,
		"message": "临时文件清理成功",
	}

	c.HandleSuccess(w, result)
}

// Shutdown 关闭控制器
func (c *SecureNoticeController) Shutdown() {
	if c.secureNoticeService != nil {
		c.secureNoticeService.Shutdown()
	}
}
