package security

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"patent-api/security/config"
	"patent-api/utils"
)

// SecureZipHandler 安全ZIP文件处理器
type SecureZipHandler struct {
	securityManager *SecurityManager
}

// NewSecureZipHandler 创建安全ZIP文件处理器
func NewSecureZipHandler(securityManager *SecurityManager) *SecureZipHandler {
	return &SecureZipHandler{
		securityManager: securityManager,
	}
}

// ProcessUploadedZip 处理上传的ZIP文件
func (h *SecureZipHandler) ProcessUploadedZip(file multipart.File, header *multipart.FileHeader, uploadDir string) (string, error) {
	// 1. 保存上传的ZIP文件
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
	zipPath := filepath.Join(uploadDir, filename)

	if err := h.saveUploadedFile(file, zipPath); err != nil {
		return "", fmt.Errorf("保存上传文件失败: %v", err)
	}

	// 2. 如果启用了加密，对ZIP文件进行加密
	if h.securityManager.IsEncryptionEnabled() {
		fileConfig := h.securityManager.configManager.GetFileConfig()
		if fileConfig.EncryptZipFiles {
			if err := h.securityManager.EncryptFileInPlace(zipPath); err != nil {
				return "", fmt.Errorf("ZIP文件加密失败: %v", err)
			}
		}
	}

	return zipPath, nil
}

// ProcessUploadedZipFromPath 处理指定路径的ZIP文件
func (h *SecureZipHandler) ProcessUploadedZipFromPath(zipPath string) error {
	// 检查文件是否存在
	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		return fmt.Errorf("ZIP文件不存在: %s", zipPath)
	}

	// 如果启用了加密，对ZIP文件进行加密
	if h.securityManager.IsEncryptionEnabled() {
		fileConfig := h.securityManager.configManager.GetFileConfig()
		if fileConfig.EncryptZipFiles {
			// 检查文件是否已经加密
			if !h.securityManager.isEncryptedFile(zipPath) {
				if err := h.securityManager.EncryptFileInPlace(zipPath); err != nil {
					return fmt.Errorf("ZIP文件加密失败: %v", err)
				}
			}
		}
	}

	return nil
}

// ExtractZipSecurely 安全解压ZIP文件
func (h *SecureZipHandler) ExtractZipSecurely(zipPath, extractDir string) error {
	// 1. 如果ZIP文件已加密，先解密
	tempZipPath := zipPath
	needCleanup := false

	if h.securityManager.IsEncryptionEnabled() && h.securityManager.isEncryptedFile(zipPath) {
		// 创建临时解密文件
		tempZipPath = zipPath + ".tmp"
		if err := h.securityManager.DecryptFile(zipPath, tempZipPath); err != nil {
			return fmt.Errorf("解密ZIP文件失败: %v", err)
		}
		needCleanup = true
	}

	// 2. 解压ZIP文件
	if err := utils.ExtractZip(tempZipPath, extractDir); err != nil {
		if needCleanup {
			os.Remove(tempZipPath)
		}
		return fmt.Errorf("解压ZIP文件失败: %v", err)
	}

	// 3. 清理临时文件
	if needCleanup {
		os.Remove(tempZipPath)
	}

	// 4. 如果启用了加密，对解压后的文件进行加密
	if h.securityManager.IsEncryptionEnabled() {
		fileConfig := h.securityManager.configManager.GetFileConfig()
		if fileConfig.EncryptExtractedFiles {
			if err := h.encryptExtractedFiles(extractDir); err != nil {
				return fmt.Errorf("解压文件加密失败: %v", err)
			}
		}
	}

	return nil
}

// saveUploadedFile 保存上传的文件
func (h *SecureZipHandler) saveUploadedFile(file multipart.File, filePath string) error {
	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	// 创建目标文件
	dst, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败: %v", err)
	}
	defer dst.Close()

	// 复制文件内容
	if _, err := io.Copy(dst, file); err != nil {
		return fmt.Errorf("复制文件失败: %v", err)
	}

	return nil
}

// encryptExtractedFiles 加密解压后的文件
func (h *SecureZipHandler) encryptExtractedFiles(extractDir string) error {
	fileConfig := h.securityManager.configManager.GetFileConfig()

	return filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 检查文件类型是否需要加密
		if !h.shouldEncryptExtractedFile(path, fileConfig) {
			return nil
		}

		// 加密文件
		if err := h.securityManager.EncryptFileInPlace(path); err != nil {
			return fmt.Errorf("加密文件失败 %s: %v", path, err)
		}

		return nil
	})
}

// shouldEncryptExtractedFile 判断解压后的文件是否需要加密
func (h *SecureZipHandler) shouldEncryptExtractedFile(filePath string, fileConfig config.FileConfig) bool {
	ext := filepath.Ext(filePath)

	// 检查是否已经是加密文件
	if ext == fileConfig.EncryptedFileExtension {
		return false
	}

	// 根据文件类型判断
	switch ext {
	case ".xml":
		return fileConfig.EncryptXMLFiles
	case ".pdf", ".tif", ".tiff", ".jpg", ".jpeg", ".png":
		return fileConfig.EncryptAttachments
	default:
		return fileConfig.EncryptExtractedFiles
	}
}

// GetSecureFilePath 获取安全文件路径（用于预览时解密）
func (h *SecureZipHandler) GetSecureFilePath(filePath string) (string, bool, error) {
	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", false, fmt.Errorf("文件不存在: %s", filePath)
	}

	// 如果不是加密文件，直接返回原路径
	if !h.securityManager.isEncryptedFile(filePath) {
		return filePath, false, nil
	}

	// 如果是加密文件，创建临时解密文件
	tempDir := filepath.Join("security", "temp")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", false, fmt.Errorf("创建临时目录失败: %v", err)
	}

	// 生成临时文件路径
	baseName := filepath.Base(filePath)
	// 移除加密扩展名
	if strings.HasSuffix(baseName, h.securityManager.configManager.GetFileConfig().EncryptedFileExtension) {
		baseName = strings.TrimSuffix(baseName, h.securityManager.configManager.GetFileConfig().EncryptedFileExtension)
	}
	tempPath := filepath.Join(tempDir, fmt.Sprintf("%d_%s", time.Now().UnixNano(), baseName))

	// 解密文件到临时路径
	if err := h.securityManager.DecryptFile(filePath, tempPath); err != nil {
		return "", false, fmt.Errorf("解密文件失败: %v", err)
	}

	return tempPath, true, nil
}

// CleanupTempFile 清理临时文件
func (h *SecureZipHandler) CleanupTempFile(tempPath string) error {
	if tempPath == "" {
		return nil
	}

	// 检查是否是临时文件路径
	if !strings.Contains(tempPath, "security/temp") {
		return fmt.Errorf("不是临时文件路径: %s", tempPath)
	}

	return os.Remove(tempPath)
}

// ValidateZipFile 验证ZIP文件
func (h *SecureZipHandler) ValidateZipFile(zipPath string) error {
	// 检查文件是否存在
	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		return fmt.Errorf("ZIP文件不存在: %s", zipPath)
	}

	// 检查文件扩展名
	if !strings.HasSuffix(strings.ToLower(zipPath), ".zip") &&
		!strings.HasSuffix(strings.ToLower(zipPath), ".enc") {
		return fmt.Errorf("不是有效的ZIP文件: %s", zipPath)
	}

	return nil
}

// GetZipInfo 获取ZIP文件信息
func (h *SecureZipHandler) GetZipInfo(zipPath string) (map[string]interface{}, error) {
	// 检查文件是否存在
	info, err := os.Stat(zipPath)
	if err != nil {
		return nil, fmt.Errorf("获取文件信息失败: %v", err)
	}

	isEncrypted := h.securityManager.isEncryptedFile(zipPath)

	return map[string]interface{}{
		"file_path":          zipPath,
		"file_name":          info.Name(),
		"file_size":          info.Size(),
		"modified_time":      info.ModTime().Format("2006-01-02 15:04:05"),
		"is_encrypted":       isEncrypted,
		"encryption_enabled": h.securityManager.IsEncryptionEnabled(),
	}, nil
}

// SecureFileManager 安全文件管理器
type SecureFileManager struct {
	securityManager *SecurityManager
}

// NewSecureFileManager 创建安全文件管理器
func NewSecureFileManager(securityManager *SecurityManager) *SecureFileManager {
	return &SecureFileManager{
		securityManager: securityManager,
	}
}

// ReadFileSecurely 安全读取文件
func (fm *SecureFileManager) ReadFileSecurely(filePath string) ([]byte, error) {
	// 如果不是加密文件，直接读取
	if !fm.securityManager.isEncryptedFile(filePath) {
		return os.ReadFile(filePath)
	}

	// 如果是加密文件，先解密再读取
	encrypted, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取加密文件失败: %v", err)
	}

	decrypted, err := fm.securityManager.cipher.Decrypt(encrypted)
	if err != nil {
		return nil, fmt.Errorf("解密文件内容失败: %v", err)
	}

	return decrypted, nil
}

// WriteFileSecurely 安全写入文件
func (fm *SecureFileManager) WriteFileSecurely(filePath string, data []byte, shouldEncrypt bool) error {
	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	// 如果不需要加密，直接写入
	if !shouldEncrypt || !fm.securityManager.IsEncryptionEnabled() {
		return os.WriteFile(filePath, data, 0644)
	}

	// 加密数据
	encrypted, err := fm.securityManager.cipher.Encrypt(data)
	if err != nil {
		return fmt.Errorf("加密数据失败: %v", err)
	}

	// 写入加密文件
	encryptedFilePath := filePath + fm.securityManager.configManager.GetFileConfig().EncryptedFileExtension
	if err := os.WriteFile(encryptedFilePath, encrypted, 0644); err != nil {
		return fmt.Errorf("写入加密文件失败: %v", err)
	}

	return nil
}

// GetFileStatus 获取文件状态
func (fm *SecureFileManager) GetFileStatus(filePath string) (map[string]interface{}, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("获取文件状态失败: %v", err)
	}

	isEncrypted := fm.securityManager.isEncryptedFile(filePath)

	return map[string]interface{}{
		"file_path":          filePath,
		"file_name":          info.Name(),
		"file_size":          info.Size(),
		"modified_time":      info.ModTime().Format("2006-01-02 15:04:05"),
		"is_encrypted":       isEncrypted,
		"encryption_enabled": fm.securityManager.IsEncryptionEnabled(),
		"can_decrypt":        isEncrypted && fm.securityManager.IsEncryptionEnabled(),
	}, nil
}
