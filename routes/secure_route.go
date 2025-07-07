package routes

import (
	"net/http"

	"patent-api/api/controller"
	"patent-api/middleware"

	"gorm.io/gorm"
)

// SetupSecureRoutes 设置安全路由
func SetupSecureRoutes(db *gorm.DB) {
	secureNoticeController := controller.NewSecureNoticeController(db)

	// 安全上传和处理
	http.HandleFunc("/api/secure/notice/upload", middleware.CORSMiddleware(secureNoticeController.UploadZipSecure))
	http.HandleFunc("/api/secure/notice/preview", middleware.CORSMiddleware(secureNoticeController.GetNoticePreviewSecure))
	http.HandleFunc("/api/secure/attachments/process", middleware.CORSMiddleware(secureNoticeController.ProcessAttachmentsSecure))

	// 安全管理
	http.HandleFunc("/api/secure/status", middleware.CORSMiddleware(secureNoticeController.GetSecurityStatus))
	http.HandleFunc("/api/secure/device/info", middleware.CORSMiddleware(secureNoticeController.GetDeviceInfo))
	http.HandleFunc("/api/secure/key/refresh", middleware.CORSMiddleware(secureNoticeController.RefreshSecurityKey))
	http.HandleFunc("/api/secure/config/validate", middleware.CORSMiddleware(secureNoticeController.ValidateSecurityConfiguration))

	// 文件加密管理
	http.HandleFunc("/api/secure/files/encrypt", middleware.CORSMiddleware(secureNoticeController.EncryptFiles))
	http.HandleFunc("/api/secure/files/decrypt", middleware.CORSMiddleware(secureNoticeController.DecryptFiles))
	http.HandleFunc("/api/secure/files/status", middleware.CORSMiddleware(secureNoticeController.GetFileEncryptionStatus))

	// 文件预览和临时文件管理
	http.HandleFunc("/api/secure/files/path", middleware.CORSMiddleware(secureNoticeController.GetSecureFilePath))
	http.HandleFunc("/api/secure/files/cleanup", middleware.CORSMiddleware(secureNoticeController.CleanupTempFile))

	// 健康检查（安全版本）
	http.HandleFunc("/api/secure/health", middleware.CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","message":"安全服务运行正常","version":"secure_v1.0"}`))
	}))
}
