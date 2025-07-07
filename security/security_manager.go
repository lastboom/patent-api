package security

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"patent-api/security/config"
	"patent-api/security/device"
	"patent-api/security/encryption"
)

// SecurityManager 安全管理器
type SecurityManager struct {
	// 配置管理
	configManager *config.SecurityConfigManager

	// 设备指纹
	deviceFingerprint *device.DeviceFingerprint

	// 加密器
	cipher *encryption.AESCipher

	// 互斥锁
	mutex sync.RWMutex

	// 初始化状态
	initialized bool

	// 错误重试计数
	retryCount int

	// 上次密钥生成时间
	lastKeyGenTime time.Time
}

// NewSecurityManager 创建安全管理器
func NewSecurityManager(configPath string) *SecurityManager {
	return &SecurityManager{
		configManager:     config.NewSecurityConfigManager(configPath),
		deviceFingerprint: device.NewDeviceFingerprint(),
		initialized:       false,
		retryCount:        0,
	}
}

// Initialize 初始化安全管理器
func (sm *SecurityManager) Initialize() error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	if sm.initialized {
		return nil
	}

	// 1. 加载配置
	if err := sm.configManager.LoadConfig(); err != nil {
		return fmt.Errorf("加载安全配置失败: %v", err)
	}

	// 2. 初始化加密器
	if err := sm.initializeCipher(); err != nil {
		return fmt.Errorf("初始化加密器失败: %v", err)
	}

	// 3. 创建必要的目录
	if err := sm.createDirectories(); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}

	// 4. 初始化日志
	if err := sm.initializeLogging(); err != nil {
		log.Printf("初始化日志失败: %v", err)
		// 日志初始化失败不影响系统运行
	}

	sm.initialized = true
	sm.logSecurityEvent("INIT", "安全管理器初始化成功", nil)

	return nil
}

// initializeCipher 初始化加密器
func (sm *SecurityManager) initializeCipher() error {
	// 生成设备密钥
	deviceKey, err := sm.deviceFingerprint.GenerateKey()
	if err != nil {
		return fmt.Errorf("生成设备密钥失败: %v", err)
	}

	// 验证密钥
	if err := sm.deviceFingerprint.ValidateKey(deviceKey); err != nil {
		return fmt.Errorf("设备密钥验证失败: %v", err)
	}

	// 创建加密器
	sm.cipher = encryption.NewAESCipherFromString(deviceKey)

	// 验证加密器
	if err := sm.cipher.ValidateKey(); err != nil {
		return fmt.Errorf("加密器验证失败: %v", err)
	}

	sm.lastKeyGenTime = time.Now()
	return nil
}

// createDirectories 创建必要的目录
func (sm *SecurityManager) createDirectories() error {
	dirs := []string{
		"logs",
		"security/config",
		"security/cache",
		"security/temp",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("创建目录 %s 失败: %v", dir, err)
		}
	}

	return nil
}

// initializeLogging 初始化日志
func (sm *SecurityManager) initializeLogging() error {
	loggingConfig := sm.configManager.GetLoggingConfig()

	if !loggingConfig.Enabled {
		return nil
	}

	// 创建日志目录
	logDir := filepath.Dir(loggingConfig.LogFile)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("创建日志目录失败: %v", err)
	}

	return nil
}

// IsEncryptionEnabled 检查是否启用加密
func (sm *SecurityManager) IsEncryptionEnabled() bool {
	return sm.configManager.IsEncryptionEnabled()
}

// EncryptFile 加密文件
func (sm *SecurityManager) EncryptFile(inputPath, outputPath string) error {
	if !sm.initialized {
		return fmt.Errorf("安全管理器未初始化")
	}

	if !sm.IsEncryptionEnabled() {
		return fmt.Errorf("加密功能未启用")
	}

	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// 检查输入文件是否存在
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("输入文件不存在: %s", inputPath)
	}

	// 记录开始时间
	startTime := time.Now()

	// 执行加密
	err := sm.cipher.EncryptFile(inputPath, outputPath)
	if err != nil {
		sm.logSecurityEvent("ENCRYPT_ERROR", fmt.Sprintf("加密文件失败: %s", inputPath), err)
		return fmt.Errorf("加密文件失败: %v", err)
	}

	// 记录成功
	duration := time.Since(startTime)
	sm.logSecurityEvent("ENCRYPT_SUCCESS", fmt.Sprintf("加密文件成功: %s -> %s (耗时: %v)", inputPath, outputPath, duration), nil)

	return nil
}

// DecryptFile 解密文件
func (sm *SecurityManager) DecryptFile(inputPath, outputPath string) error {
	if !sm.initialized {
		return fmt.Errorf("安全管理器未初始化")
	}

	if !sm.IsEncryptionEnabled() {
		return fmt.Errorf("加密功能未启用")
	}

	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// 检查输入文件是否存在
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("输入文件不存在: %s", inputPath)
	}

	// 记录开始时间
	startTime := time.Now()

	// 执行解密
	err := sm.cipher.DecryptFile(inputPath, outputPath)
	if err != nil {
		sm.logSecurityEvent("DECRYPT_ERROR", fmt.Sprintf("解密文件失败: %s", inputPath), err)
		return fmt.Errorf("解密文件失败: %v", err)
	}

	// 记录成功
	duration := time.Since(startTime)
	sm.logSecurityEvent("DECRYPT_SUCCESS", fmt.Sprintf("解密文件成功: %s -> %s (耗时: %v)", inputPath, outputPath, duration), nil)

	return nil
}

// EncryptFileInPlace 就地加密文件
func (sm *SecurityManager) EncryptFileInPlace(filePath string) error {
	if !sm.initialized {
		return fmt.Errorf("安全管理器未初始化")
	}

	if !sm.IsEncryptionEnabled() {
		return fmt.Errorf("加密功能未启用")
	}

	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("文件不存在: %s", filePath)
	}

	// 记录开始时间
	startTime := time.Now()

	// 执行就地加密
	err := sm.cipher.EncryptFileInPlace(filePath)
	if err != nil {
		sm.logSecurityEvent("ENCRYPT_IN_PLACE_ERROR", fmt.Sprintf("就地加密文件失败: %s", filePath), err)
		return fmt.Errorf("就地加密文件失败: %v", err)
	}

	// 记录成功
	duration := time.Since(startTime)
	sm.logSecurityEvent("ENCRYPT_IN_PLACE_SUCCESS", fmt.Sprintf("就地加密文件成功: %s (耗时: %v)", filePath, duration), nil)

	return nil
}

// DecryptFileInPlace 就地解密文件
func (sm *SecurityManager) DecryptFileInPlace(filePath string) error {
	if !sm.initialized {
		return fmt.Errorf("安全管理器未初始化")
	}

	if !sm.IsEncryptionEnabled() {
		return fmt.Errorf("加密功能未启用")
	}

	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("文件不存在: %s", filePath)
	}

	// 记录开始时间
	startTime := time.Now()

	// 执行就地解密
	err := sm.cipher.DecryptFileInPlace(filePath)
	if err != nil {
		sm.logSecurityEvent("DECRYPT_IN_PLACE_ERROR", fmt.Sprintf("就地解密文件失败: %s", filePath), err)
		return fmt.Errorf("就地解密文件失败: %v", err)
	}

	// 记录成功
	duration := time.Since(startTime)
	sm.logSecurityEvent("DECRYPT_IN_PLACE_SUCCESS", fmt.Sprintf("就地解密文件成功: %s (耗时: %v)", filePath, duration), nil)

	return nil
}

// EncryptDirectory 加密目录下的所有文件
func (sm *SecurityManager) EncryptDirectory(dirPath string) error {
	if !sm.initialized {
		return fmt.Errorf("安全管理器未初始化")
	}

	if !sm.IsEncryptionEnabled() {
		return fmt.Errorf("加密功能未启用")
	}

	fileConfig := sm.configManager.GetFileConfig()
	startTime := time.Now()
	encryptedCount := 0
	errorCount := 0

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 检查文件类型是否需要加密
		if !sm.shouldEncryptFile(path, fileConfig) {
			return nil
		}

		// 加密文件
		if err := sm.EncryptFileInPlace(path); err != nil {
			log.Printf("加密文件失败: %s, 错误: %v", path, err)
			errorCount++
			return nil // 继续处理其他文件
		}

		encryptedCount++
		return nil
	})

	if err != nil {
		return fmt.Errorf("遍历目录失败: %v", err)
	}

	duration := time.Since(startTime)
	sm.logSecurityEvent("ENCRYPT_DIRECTORY", fmt.Sprintf("加密目录: %s, 成功: %d, 失败: %d, 耗时: %v", dirPath, encryptedCount, errorCount, duration), nil)

	return nil
}

// DecryptDirectory 解密目录下的所有文件
func (sm *SecurityManager) DecryptDirectory(dirPath string) error {
	if !sm.initialized {
		return fmt.Errorf("安全管理器未初始化")
	}

	if !sm.IsEncryptionEnabled() {
		return fmt.Errorf("加密功能未启用")
	}

	startTime := time.Now()
	decryptedCount := 0
	errorCount := 0

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 检查文件是否为加密文件
		if !sm.isEncryptedFile(path) {
			return nil
		}

		// 解密文件
		if err := sm.DecryptFileInPlace(path); err != nil {
			log.Printf("解密文件失败: %s, 错误: %v", path, err)
			errorCount++
			return nil // 继续处理其他文件
		}

		decryptedCount++
		return nil
	})

	if err != nil {
		return fmt.Errorf("遍历目录失败: %v", err)
	}

	duration := time.Since(startTime)
	sm.logSecurityEvent("DECRYPT_DIRECTORY", fmt.Sprintf("解密目录: %s, 成功: %d, 失败: %d, 耗时: %v", dirPath, decryptedCount, errorCount, duration), nil)

	return nil
}

// shouldEncryptFile 判断文件是否需要加密
func (sm *SecurityManager) shouldEncryptFile(filePath string, fileConfig config.FileConfig) bool {
	ext := filepath.Ext(filePath)

	// 检查是否已经是加密文件
	if ext == fileConfig.EncryptedFileExtension {
		return false
	}

	// 根据文件类型判断
	switch ext {
	case ".zip":
		return fileConfig.EncryptZipFiles
	case ".xml":
		return fileConfig.EncryptXMLFiles
	case ".pdf", ".tif", ".tiff", ".jpg", ".jpeg", ".png":
		return fileConfig.EncryptAttachments
	default:
		return fileConfig.EncryptExtractedFiles
	}
}

// isEncryptedFile 判断文件是否为加密文件
func (sm *SecurityManager) isEncryptedFile(filePath string) bool {
	fileConfig := sm.configManager.GetFileConfig()
	return filepath.Ext(filePath) == fileConfig.EncryptedFileExtension
}

// IsEncryptedFile 公共方法：判断文件是否为加密文件
func (sm *SecurityManager) IsEncryptedFile(filePath string) bool {
	if !sm.initialized {
		return false
	}
	return sm.isEncryptedFile(filePath)
}

// GetDeviceFingerprint 获取设备指纹
func (sm *SecurityManager) GetDeviceFingerprint() (string, error) {
	if !sm.initialized {
		return "", fmt.Errorf("安全管理器未初始化")
	}

	return sm.deviceFingerprint.GenerateKey()
}

// GetKeyFingerprint 获取密钥指纹
func (sm *SecurityManager) GetKeyFingerprint() string {
	if !sm.initialized || sm.cipher == nil {
		return ""
	}

	return sm.cipher.GetKeyFingerprint()
}

// RefreshKey 刷新密钥
func (sm *SecurityManager) RefreshKey() error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	// 清除设备指纹缓存
	sm.deviceFingerprint.ClearCache()

	// 重新初始化加密器
	return sm.initializeCipher()
}

// GetSecurityStatus 获取安全状态
func (sm *SecurityManager) GetSecurityStatus() map[string]interface{} {
	status := map[string]interface{}{
		"initialized":        sm.initialized,
		"encryption_enabled": sm.IsEncryptionEnabled(),
		"key_fingerprint":    sm.GetKeyFingerprint(),
		"last_key_gen_time":  sm.lastKeyGenTime.Format("2006-01-02 15:04:05"),
		"retry_count":        sm.retryCount,
		"config_info":        sm.configManager.GetConfigInfo(),
	}

	if sm.initialized {
		if deviceKey, err := sm.GetDeviceFingerprint(); err == nil {
			status["device_fingerprint"] = deviceKey[:16] + "..." // 只显示前16个字符
		}
	}

	return status
}

// GetDeviceInfo 获取设备信息
func (sm *SecurityManager) GetDeviceInfo() map[string]interface{} {
	if !sm.initialized {
		return map[string]interface{}{
			"error": "安全管理器未初始化",
		}
	}

	return sm.deviceFingerprint.GetDebugInfo()
}

// logSecurityEvent 记录安全事件
func (sm *SecurityManager) logSecurityEvent(eventType, message string, err error) {
	if !sm.initialized {
		return
	}

	loggingConfig := sm.configManager.GetLoggingConfig()
	if !loggingConfig.Enabled {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	keyFingerprint := sm.GetKeyFingerprint()

	logMessage := fmt.Sprintf("[%s] %s | %s | Key: %s", timestamp, eventType, message, keyFingerprint)

	if err != nil {
		logMessage += fmt.Sprintf(" | Error: %v", err)
	}

	// 写入日志文件
	if loggingConfig.LogFile != "" {
		logFile, err := os.OpenFile(loggingConfig.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err == nil {
			logFile.WriteString(logMessage + "\n")
			logFile.Close()
		}
	}

	// 同时输出到控制台
	log.Printf("SECURITY: %s", logMessage)
}

// ValidateConfiguration 验证配置
func (sm *SecurityManager) ValidateConfiguration() error {
	if !sm.initialized {
		return fmt.Errorf("安全管理器未初始化")
	}

	config := sm.configManager.GetConfig()

	// 验证加密配置
	if config.Encryption.Enabled && sm.cipher == nil {
		return fmt.Errorf("加密已启用但加密器未初始化")
	}

	// 验证设备指纹
	if deviceKey, err := sm.deviceFingerprint.GenerateKey(); err != nil {
		return fmt.Errorf("设备指纹生成失败: %v", err)
	} else if err := sm.deviceFingerprint.ValidateKey(deviceKey); err != nil {
		return fmt.Errorf("设备指纹验证失败: %v", err)
	}

	return nil
}

// Shutdown 关闭安全管理器
func (sm *SecurityManager) Shutdown() {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	if sm.initialized {
		sm.logSecurityEvent("SHUTDOWN", "安全管理器关闭", nil)
		sm.initialized = false
		sm.cipher = nil
		sm.deviceFingerprint.ClearCache()
	}
}
