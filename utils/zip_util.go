package utils

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// ExtractZip 解压ZIP文件到指定目录
func ExtractZip(src, dest string) error {
	// 打开ZIP文件
	reader, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("打开ZIP文件失败: %v", err)
	}
	defer reader.Close()

	// 创建目标目录
	if err := os.MkdirAll(dest, 0755); err != nil {
		return fmt.Errorf("创建目标目录失败: %v", err)
	}

	// 解压每个文件
	for _, file := range reader.File {
		err := extractFile(file, dest)
		if err != nil {
			// 如果解压失败，记录错误但继续处理其他文件
			fmt.Printf("警告: 解压文件 %s 失败: %v\n", file.Name, err)
			continue
		}
	}

	return nil
}

// extractFile 解压单个文件
func extractFile(file *zip.File, destDir string) error {
	// 处理文件名编码问题
	fileName := file.Name

	// 尝试处理中文文件名编码问题
	if !isValidUTF8(fileName) {
		// 如果不是有效的UTF-8，尝试从GBK转换
		if convertedName := convertFromGBK(fileName); convertedName != "" {
			fileName = convertedName
		} else {
			// 如果转换失败，使用安全的文件名
			fileName = generateSafeFileName(fileName)
		}
	}

	// 构建目标路径
	destPath := filepath.Join(destDir, fileName)

	// 确保路径安全（防止路径遍历攻击）
	if !strings.HasPrefix(destPath, filepath.Clean(destDir)+string(os.PathSeparator)) {
		return fmt.Errorf("无效的文件路径: %s", fileName)
	}

	// 创建目录
	if file.FileInfo().IsDir() {
		return os.MkdirAll(destPath, file.FileInfo().Mode())
	}

	// 确保父目录存在
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}

	// 打开ZIP中的文件
	fileReader, err := file.Open()
	if err != nil {
		return err
	}
	defer fileReader.Close()

	// 创建目标文件
	targetFile, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.FileInfo().Mode())
	if err != nil {
		return err
	}
	defer targetFile.Close()

	// 复制文件内容
	_, err = io.Copy(targetFile, fileReader)
	return err
}

// isValidUTF8 检查字符串是否为有效的UTF-8编码
func isValidUTF8(s string) bool {
	return utf8.ValidString(s)
}

// convertFromGBK 尝试从GBK编码转换为UTF-8
func convertFromGBK(s string) string {
	decoder := simplifiedchinese.GBK.NewDecoder()
	reader := transform.NewReader(strings.NewReader(s), decoder)
	decoded, err := io.ReadAll(reader)
	if err != nil {
		return ""
	}
	return string(decoded)
}

// generateSafeFileName 生成安全的文件名
func generateSafeFileName(originalName string) string {
	// 移除非ASCII字符，保留基本的文件名结构
	reg := regexp.MustCompile(`[^\x00-\x7F]+`)
	safeName := reg.ReplaceAllString(originalName, "_")

	// 如果文件名为空或只有特殊字符，使用默认名称
	if strings.TrimSpace(safeName) == "" || safeName == "_" {
		safeName = "unknown_file"
	}

	// 保留文件扩展名
	if ext := filepath.Ext(originalName); ext != "" && utf8.ValidString(ext) {
		safeName = strings.TrimSuffix(safeName, ext) + ext
	}

	return safeName
}
