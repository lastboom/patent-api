package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// SecurityConfig 安全配置
type SecurityConfig struct {
	// 加密配置
	Encryption EncryptionConfig `json:"encryption"`

	// 设备配置
	Device DeviceConfig `json:"device"`

	// 文件配置
	File FileConfig `json:"file"`

	// 日志配置
	Logging LoggingConfig `json:"logging"`

	// 性能配置
	Performance PerformanceConfig `json:"performance"`

	// 安全策略
	Policy SecurityPolicy `json:"policy"`

	// 更新时间
	UpdatedAt time.Time `json:"updated_at"`
}

// EncryptionConfig 加密配置
type EncryptionConfig struct {
	// 是否启用加密
	Enabled bool `json:"enabled"`

	// 加密算法
	Algorithm string `json:"algorithm"`

	// 密钥长度
	KeyLength int `json:"key_length"`

	// 密钥缓存时间（分钟）
	KeyCacheTimeout int `json:"key_cache_timeout"`

	// 是否验证密钥强度
	ValidateKeyStrength bool `json:"validate_key_strength"`
}

// DeviceConfig 设备配置
type DeviceConfig struct {
	// 设备指纹缓存时间（分钟）
	FingerprintCacheTimeout int `json:"fingerprint_cache_timeout"`

	// 是否包含网络信息
	IncludeNetworkInfo bool `json:"include_network_info"`

	// 是否包含硬件信息
	IncludeHardwareInfo bool `json:"include_hardware_info"`

	// 是否包含文件系统信息
	IncludeFileSystemInfo bool `json:"include_filesystem_info"`

	// 是否包含进程信息
	IncludeProcessInfo bool `json:"include_process_info"`
}

// FileConfig 文件配置
type FileConfig struct {
	// 是否加密ZIP文件
	EncryptZipFiles bool `json:"encrypt_zip_files"`

	// 是否加密解压文件
	EncryptExtractedFiles bool `json:"encrypt_extracted_files"`

	// 是否加密XML文件
	EncryptXMLFiles bool `json:"encrypt_xml_files"`

	// 是否加密附件文件
	EncryptAttachments bool `json:"encrypt_attachments"`

	// 加密文件扩展名
	EncryptedFileExtension string `json:"encrypted_file_extension"`

	// 临时文件保留时间（小时）
	TempFileRetentionHours int `json:"temp_file_retention_hours"`

	// 是否自动清理临时文件
	AutoCleanTempFiles bool `json:"auto_clean_temp_files"`
}

// LoggingConfig 日志配置
type LoggingConfig struct {
	// 是否启用安全日志
	Enabled bool `json:"enabled"`

	// 日志级别
	Level string `json:"level"`

	// 日志文件路径
	LogFile string `json:"log_file"`

	// 日志文件大小限制（MB）
	MaxFileSize int `json:"max_file_size"`

	// 是否记录加密操作
	LogEncryption bool `json:"log_encryption"`

	// 是否记录解密操作
	LogDecryption bool `json:"log_decryption"`

	// 是否记录设备信息
	LogDeviceInfo bool `json:"log_device_info"`

	// 是否记录文件操作
	LogFileOperations bool `json:"log_file_operations"`
}

// PerformanceConfig 性能配置
type PerformanceConfig struct {
	// 并发加密线程数
	ConcurrentEncryption int `json:"concurrent_encryption"`

	// 文件分块大小（KB）
	FileChunkSize int `json:"file_chunk_size"`

	// 大文件阈值（MB）
	LargeFileThreshold int `json:"large_file_threshold"`

	// 是否使用内存缓存
	UseMemoryCache bool `json:"use_memory_cache"`

	// 内存缓存大小（MB）
	MemoryCacheSize int `json:"memory_cache_size"`
}

// SecurityPolicy 安全策略
type SecurityPolicy struct {
	// 是否强制加密
	ForceEncryption bool `json:"force_encryption"`

	// 是否允许明文备份
	AllowPlaintextBackup bool `json:"allow_plaintext_backup"`

	// 密钥轮换周期（天）
	KeyRotationDays int `json:"key_rotation_days"`

	// 是否启用密钥验证
	EnableKeyValidation bool `json:"enable_key_validation"`

	// 最大失败重试次数
	MaxRetryAttempts int `json:"max_retry_attempts"`

	// 是否启用审计日志
	EnableAuditLog bool `json:"enable_audit_log"`
}

// SecurityConfigManager 安全配置管理器
type SecurityConfigManager struct {
	config     *SecurityConfig
	configPath string
	mutex      sync.RWMutex
}

// NewSecurityConfigManager 创建安全配置管理器
func NewSecurityConfigManager(configPath string) *SecurityConfigManager {
	return &SecurityConfigManager{
		configPath: configPath,
	}
}

// LoadConfig 加载配置
func (m *SecurityConfigManager) LoadConfig() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 如果配置文件不存在，创建默认配置
	if _, err := os.Stat(m.configPath); os.IsNotExist(err) {
		m.config = m.getDefaultConfig()
		return m.saveConfig()
	}

	// 读取配置文件
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析JSON
	config := &SecurityConfig{}
	if err := json.Unmarshal(data, config); err != nil {
		return fmt.Errorf("解析配置文件失败: %v", err)
	}

	// 验证配置
	if err := m.validateConfig(config); err != nil {
		return fmt.Errorf("配置验证失败: %v", err)
	}

	m.config = config
	return nil
}

// SaveConfig 保存配置
func (m *SecurityConfigManager) SaveConfig() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	return m.saveConfig()
}

// saveConfig 内部保存配置方法
func (m *SecurityConfigManager) saveConfig() error {
	// 创建配置目录
	if err := os.MkdirAll(filepath.Dir(m.configPath), 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %v", err)
	}

	// 更新时间戳
	m.config.UpdatedAt = time.Now()

	// 序列化配置
	data, err := json.MarshalIndent(m.config, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %v", err)
	}

	// 写入文件
	if err := os.WriteFile(m.configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %v", err)
	}

	return nil
}

// GetConfig 获取配置
func (m *SecurityConfigManager) GetConfig() *SecurityConfig {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if m.config == nil {
		return m.getDefaultConfig()
	}

	// 返回配置副本
	configCopy := *m.config
	return &configCopy
}

// UpdateConfig 更新配置
func (m *SecurityConfigManager) UpdateConfig(config *SecurityConfig) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 验证配置
	if err := m.validateConfig(config); err != nil {
		return fmt.Errorf("配置验证失败: %v", err)
	}

	m.config = config
	return m.saveConfig()
}

// IsEncryptionEnabled 检查是否启用加密
func (m *SecurityConfigManager) IsEncryptionEnabled() bool {
	config := m.GetConfig()
	return config.Encryption.Enabled
}

// GetEncryptionConfig 获取加密配置
func (m *SecurityConfigManager) GetEncryptionConfig() EncryptionConfig {
	config := m.GetConfig()
	return config.Encryption
}

// GetDeviceConfig 获取设备配置
func (m *SecurityConfigManager) GetDeviceConfig() DeviceConfig {
	config := m.GetConfig()
	return config.Device
}

// GetFileConfig 获取文件配置
func (m *SecurityConfigManager) GetFileConfig() FileConfig {
	config := m.GetConfig()
	return config.File
}

// GetLoggingConfig 获取日志配置
func (m *SecurityConfigManager) GetLoggingConfig() LoggingConfig {
	config := m.GetConfig()
	return config.Logging
}

// GetPerformanceConfig 获取性能配置
func (m *SecurityConfigManager) GetPerformanceConfig() PerformanceConfig {
	config := m.GetConfig()
	return config.Performance
}

// GetSecurityPolicy 获取安全策略
func (m *SecurityConfigManager) GetSecurityPolicy() SecurityPolicy {
	config := m.GetConfig()
	return config.Policy
}

// getDefaultConfig 获取默认配置
func (m *SecurityConfigManager) getDefaultConfig() *SecurityConfig {
	return &SecurityConfig{
		Encryption: EncryptionConfig{
			Enabled:             true,
			Algorithm:           "AES-256-GCM",
			KeyLength:           32,
			KeyCacheTimeout:     30,
			ValidateKeyStrength: true,
		},
		Device: DeviceConfig{
			FingerprintCacheTimeout: 30,
			IncludeNetworkInfo:      true,
			IncludeHardwareInfo:     true,
			IncludeFileSystemInfo:   true,
			IncludeProcessInfo:      false,
		},
		File: FileConfig{
			EncryptZipFiles:        true,
			EncryptExtractedFiles:  true,
			EncryptXMLFiles:        true,
			EncryptAttachments:     true,
			EncryptedFileExtension: ".enc",
			TempFileRetentionHours: 24,
			AutoCleanTempFiles:     true,
		},
		Logging: LoggingConfig{
			Enabled:           true,
			Level:             "INFO",
			LogFile:           "logs/security.log",
			MaxFileSize:       10,
			LogEncryption:     true,
			LogDecryption:     true,
			LogDeviceInfo:     false,
			LogFileOperations: true,
		},
		Performance: PerformanceConfig{
			ConcurrentEncryption: 4,
			FileChunkSize:        1024,
			LargeFileThreshold:   10,
			UseMemoryCache:       true,
			MemoryCacheSize:      100,
		},
		Policy: SecurityPolicy{
			ForceEncryption:      true,
			AllowPlaintextBackup: false,
			KeyRotationDays:      90,
			EnableKeyValidation:  true,
			MaxRetryAttempts:     3,
			EnableAuditLog:       true,
		},
		UpdatedAt: time.Now(),
	}
}

// validateConfig 验证配置
func (m *SecurityConfigManager) validateConfig(config *SecurityConfig) error {
	// 验证加密配置
	if config.Encryption.KeyLength < 16 || config.Encryption.KeyLength > 64 {
		return fmt.Errorf("密钥长度必须在16-64字节之间")
	}

	if config.Encryption.KeyCacheTimeout < 1 || config.Encryption.KeyCacheTimeout > 1440 {
		return fmt.Errorf("密钥缓存时间必须在1-1440分钟之间")
	}

	// 验证设备配置
	if config.Device.FingerprintCacheTimeout < 1 || config.Device.FingerprintCacheTimeout > 1440 {
		return fmt.Errorf("设备指纹缓存时间必须在1-1440分钟之间")
	}

	// 验证文件配置
	if config.File.TempFileRetentionHours < 1 || config.File.TempFileRetentionHours > 168 {
		return fmt.Errorf("临时文件保留时间必须在1-168小时之间")
	}

	// 验证性能配置
	if config.Performance.ConcurrentEncryption < 1 || config.Performance.ConcurrentEncryption > 32 {
		return fmt.Errorf("并发加密线程数必须在1-32之间")
	}

	if config.Performance.FileChunkSize < 64 || config.Performance.FileChunkSize > 10240 {
		return fmt.Errorf("文件分块大小必须在64-10240KB之间")
	}

	// 验证安全策略
	if config.Policy.KeyRotationDays < 1 || config.Policy.KeyRotationDays > 365 {
		return fmt.Errorf("密钥轮换周期必须在1-365天之间")
	}

	if config.Policy.MaxRetryAttempts < 1 || config.Policy.MaxRetryAttempts > 10 {
		return fmt.Errorf("最大重试次数必须在1-10之间")
	}

	return nil
}

// ResetToDefaults 重置为默认配置
func (m *SecurityConfigManager) ResetToDefaults() error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.config = m.getDefaultConfig()
	return m.saveConfig()
}

// GetConfigInfo 获取配置信息摘要
func (m *SecurityConfigManager) GetConfigInfo() map[string]interface{} {
	config := m.GetConfig()

	return map[string]interface{}{
		"encryption_enabled":   config.Encryption.Enabled,
		"encryption_algorithm": config.Encryption.Algorithm,
		"device_fingerprint":   config.Device.FingerprintCacheTimeout,
		"file_encryption":      config.File.EncryptZipFiles,
		"logging_enabled":      config.Logging.Enabled,
		"force_encryption":     config.Policy.ForceEncryption,
		"config_file":          m.configPath,
		"last_updated":         config.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
