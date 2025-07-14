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

	"log"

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

// ExtractNestedZip 解压嵌套的ZIP文件（支持新版通知书结构）
func ExtractNestedZip(src, dest string) error {
	log.Printf("📦 开始处理嵌套ZIP文件: %s", src)

	// 第一步：解压外层ZIP文件
	tempDir := filepath.Join(dest, "temp_extract")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return fmt.Errorf("创建临时目录失败: %v", err)
	}
	defer os.RemoveAll(tempDir) // 清理临时目录

	// 解压外层ZIP
	if err := ExtractZip(src, tempDir); err != nil {
		return fmt.Errorf("解压外层ZIP失败: %v", err)
	}

	log.Printf("✅ 外层ZIP解压完成")

	// 第二步：查找并解压内层ZIP文件
	err := filepath.Walk(tempDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 检查是否是ZIP文件且文件名是纯数字
		if strings.HasSuffix(strings.ToLower(info.Name()), ".zip") {
			fileName := strings.TrimSuffix(info.Name(), ".zip")
			if IsNumericFileName(fileName) {
				log.Printf("🔍 发现内层ZIP文件: %s (发文序列号: %s)", info.Name(), fileName)

				// 创建以发文序列号命名的目录
				innerExtractDir := filepath.Join(dest, fileName)
				if err := os.MkdirAll(innerExtractDir, 0755); err != nil {
					log.Printf("创建内层解压目录失败: %v", err)
					return nil // 继续处理其他文件
				}

				// 解压内层ZIP文件
				if err := ExtractZip(path, innerExtractDir); err != nil {
					log.Printf("解压内层ZIP失败 %s: %v", path, err)
					return nil // 继续处理其他文件
				}

				log.Printf("✅ 内层ZIP解压完成: %s -> %s", info.Name(), innerExtractDir)

				// 处理解压后的文件
				if err := processExtractedFiles(innerExtractDir, fileName); err != nil {
					log.Printf("处理解压文件失败: %v", err)
				}
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("遍历临时目录失败: %v", err)
	}

	log.Printf("🎉 嵌套ZIP文件处理完成")
	return nil
}

// IsNumericFileName 检查文件名是否为纯数字
func IsNumericFileName(filename string) bool {
	if len(filename) == 0 {
		return false
	}

	for _, char := range filename {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

// processExtractedFiles 处理解压后的文件
func processExtractedFiles(extractDir, serialNumber string) error {
	log.Printf("📋 处理解压文件，发文序列号: %s", serialNumber)

	var listFile, pdfFile string
	var noticeCode string

	// 遍历解压目录，查找list文件和PDF文件
	err := filepath.Walk(extractDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		fileName := info.Name()
		ext := strings.ToLower(filepath.Ext(fileName))

		// 查找list文件
		if strings.Contains(strings.ToLower(fileName), "list") {
			listFile = path
			log.Printf("🔍 找到list文件: %s", fileName)
		}

		// 查找PDF文件（数字+.pdf格式）
		if ext == ".pdf" {
			baseName := strings.TrimSuffix(fileName, ".pdf")
			if IsNumericFileName(baseName) {
				pdfFile = path
				noticeCode = baseName
				log.Printf("🔍 找到PDF文件: %s (通知书编码: %s)", fileName, noticeCode)
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("遍历解压目录失败: %v", err)
	}

	// 根据通知书编码查找通知书名称
	if noticeCode != "" {
		noticeName := getNoticeNameByCode(noticeCode)
		if noticeName != "" {
			log.Printf("📝 通知书信息: 编码=%s, 名称=%s", noticeCode, noticeName)
		} else {
			log.Printf("⚠️  未找到通知书编码 %s 对应的名称", noticeCode)
		}
	}

	// 创建处理结果目录结构
	if err := createProcessedStructure(extractDir, serialNumber, noticeCode, listFile, pdfFile); err != nil {
		return fmt.Errorf("创建处理结构失败: %v", err)
	}

	return nil
}

// getNoticeNameByCode 根据通知书编码获取通知书名称
func getNoticeNameByCode(code string) string {
	// 通知书编码映射表（从guize.txt文件中读取）
	noticeMap := map[string]string{
		"200101": "专利申请受理通知书",
		"200021": "费用减缴审批通知书",
		"200602": "办理登记手续通知书",
		"200028": "手续合格通知书",
		"200701": "缴费通知书",
		"210401": "第一次审查意见通知书",
		"400002": "实用新型专利证书",
		"210304": "发明专利申请初步审查合格通知书",
		"220302": "第N次补正通知书",
		"220301": "第N次审查意见通知书",
		"210308": "发明专利申请公布及进入实质审查通知书",
		"210403": "第N次审查意见通知书",
		"200103": "缴纳申请费通知书",
		"210305": "发明专利申请公布通知书",
		"200020": "审查业务专用函",
		"200023": "视为未提出通知书",
		"200022": "视为撤回通知书",
		"200702": "专利权终止通知书",
		"210407": "驳回决定",
		"200305": "驳回决定",
		"230301": "第N次补正通知书",
		"210302": "补正通知书",
		"400003": "外观设计专利证书",
		"200601": "视为放弃取得专利权通知书",
		"200026": "恢复权利请求审批通知书",
		"230302": "第N次审查意见通知书",
		"210307": "发明专利申请进入实质审查阶段通知书",
		"200029": "办理手续补正通知书",
		"400001": "发明专利证书",
		"200027": "退款审批通知书",
		"200301": "重新确定申请日通知书",
		"200032": "办理恢复权利手续补正通知书",
		"200905": "复审请求受理通知书",
		"200025": "修改更正通知书",
		"200912": "复审决定书（首页）",
		"200024": "延长期限审批通知书",
		"200031": "补缴费用通知书",
		"210306": "实审请求期限届满前通知书",
		"200047": "专利申请停止优先审知书",
		"200102": "文件不受理通知书",
		"200913": "复审案件结案通知书",
	}

	return noticeMap[code]
}

// createProcessedStructure 创建处理后的目录结构
func createProcessedStructure(extractDir, serialNumber, noticeCode, listFile, pdfFile string) error {
	// 创建标准的目录结构，以便现有的解析器能够处理
	processedDir := filepath.Join(extractDir, "processed")
	if err := os.MkdirAll(processedDir, 0755); err != nil {
		return fmt.Errorf("创建处理目录失败: %v", err)
	}

	// 如果有list文件，复制到processed目录
	if listFile != "" {
		destListFile := filepath.Join(processedDir, "list.xml")
		if err := copyFile(listFile, destListFile); err != nil {
			log.Printf("复制list文件失败: %v", err)
		}
	}

	// 如果有PDF文件，复制到processed目录
	if pdfFile != "" {
		destPdfFile := filepath.Join(processedDir, fmt.Sprintf("%s_%s.pdf", serialNumber, noticeCode))
		if err := copyFile(pdfFile, destPdfFile); err != nil {
			log.Printf("复制PDF文件失败: %v", err)
		}
	}

	return nil
}

// copyFile 复制文件
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}
