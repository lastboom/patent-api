package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// AESCipher AES加密器
type AESCipher struct {
	key []byte
}

// NewAESCipher 创建AES加密器
func NewAESCipher(key []byte) *AESCipher {
	// 使用SHA256哈希确保密钥长度为32字节（AES-256）
	hash := sha256.Sum256(key)
	return &AESCipher{
		key: hash[:],
	}
}

// NewAESCipherFromString 从字符串创建AES加密器
func NewAESCipherFromString(keyStr string) *AESCipher {
	return NewAESCipher([]byte(keyStr))
}

// Encrypt 加密数据
func (c *AESCipher) Encrypt(data []byte) ([]byte, error) {
	// 创建AES cipher
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return nil, fmt.Errorf("创建AES cipher失败: %v", err)
	}

	// 使用GCM模式
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("创建GCM模式失败: %v", err)
	}

	// 生成随机nonce
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("生成nonce失败: %v", err)
	}

	// 加密数据
	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

// Decrypt 解密数据
func (c *AESCipher) Decrypt(ciphertext []byte) ([]byte, error) {
	// 创建AES cipher
	block, err := aes.NewCipher(c.key)
	if err != nil {
		return nil, fmt.Errorf("创建AES cipher失败: %v", err)
	}

	// 使用GCM模式
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("创建GCM模式失败: %v", err)
	}

	// 检查密文长度
	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("密文长度不足")
	}

	// 分离nonce和密文
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	// 解密数据
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("解密失败: %v", err)
	}

	return plaintext, nil
}

// EncryptFile 加密文件
func (c *AESCipher) EncryptFile(inputPath, outputPath string) error {
	// 读取文件
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("读取文件失败: %v", err)
	}

	// 加密数据
	encrypted, err := c.Encrypt(data)
	if err != nil {
		return fmt.Errorf("加密失败: %v", err)
	}

	// 写入加密文件
	err = os.WriteFile(outputPath, encrypted, 0644)
	if err != nil {
		return fmt.Errorf("写入加密文件失败: %v", err)
	}

	return nil
}

// DecryptFile 解密文件
func (c *AESCipher) DecryptFile(inputPath, outputPath string) error {
	// 读取加密文件
	encrypted, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("读取加密文件失败: %v", err)
	}

	// 解密数据
	decrypted, err := c.Decrypt(encrypted)
	if err != nil {
		return fmt.Errorf("解密失败: %v", err)
	}

	// 写入解密文件
	err = os.WriteFile(outputPath, decrypted, 0644)
	if err != nil {
		return fmt.Errorf("写入解密文件失败: %v", err)
	}

	return nil
}

// EncryptFileInPlace 就地加密文件
func (c *AESCipher) EncryptFileInPlace(filePath string) error {
	tmpPath := filePath + ".tmp"

	// 加密到临时文件
	err := c.EncryptFile(filePath, tmpPath)
	if err != nil {
		return err
	}

	// 替换原文件
	err = os.Rename(tmpPath, filePath)
	if err != nil {
		os.Remove(tmpPath) // 清理临时文件
		return fmt.Errorf("替换文件失败: %v", err)
	}

	return nil
}

// DecryptFileInPlace 就地解密文件
func (c *AESCipher) DecryptFileInPlace(filePath string) error {
	tmpPath := filePath + ".tmp"

	// 解密到临时文件
	err := c.DecryptFile(filePath, tmpPath)
	if err != nil {
		return err
	}

	// 替换原文件
	err = os.Rename(tmpPath, filePath)
	if err != nil {
		os.Remove(tmpPath) // 清理临时文件
		return fmt.Errorf("替换文件失败: %v", err)
	}

	return nil
}

// GetKeyFingerprint 获取密钥指纹（用于验证和日志）
func (c *AESCipher) GetKeyFingerprint() string {
	hash := sha256.Sum256(c.key)
	return hex.EncodeToString(hash[:8]) // 取前8字节作为指纹
}

// ValidateKey 验证密钥强度
func (c *AESCipher) ValidateKey() error {
	if len(c.key) != 32 {
		return fmt.Errorf("密钥长度必须为32字节（AES-256）")
	}
	return nil
}
