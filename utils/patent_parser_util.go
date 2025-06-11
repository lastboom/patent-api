package utils

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"patent-api/internal/parser"

	"gorm.io/gorm"
)

// PatentParserUtil 专利解析工具类
type PatentParserUtil struct {
	db *gorm.DB
}

// NewPatentParserUtil 创建专利解析工具实例
func NewPatentParserUtil(db *gorm.DB) *PatentParserUtil {
	return &PatentParserUtil{
		db: db,
	}
}

// ParseResult 解析结果
type ParseResult struct {
	Success          bool   `json:"success"`
	Message          string `json:"message"`
	ProcessedFiles   int    `json:"processedFiles"`
	TotalNotices     int    `json:"totalNotices"`
	TotalAttachments int    `json:"totalAttachments"`
	TotalCustomers   int    `json:"totalCustomers"`
	TotalAgents      int    `json:"totalAgents"`
	TotalFeeRecords  int    `json:"totalFeeRecords"`
	ErrorCount       int    `json:"errorCount"`
}

// ParseFromDirectory 从目录解析专利数据
func (p *PatentParserUtil) ParseFromDirectory(outputDir string) (*ParseResult, error) {
	log.Printf("🚀 开始解析目录: %s", outputDir)

	// 检查目录是否存在
	if _, err := os.Stat(outputDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("目录不存在: %s", outputDir)
	}

	// 创建解析器
	patentParser := parser.NewPatentParser(p.db)

	// 开始解析
	err := patentParser.ParseDirectory(outputDir)
	if err != nil {
		log.Printf("解析过程中出现错误: %v", err)
		// 不直接返回错误，而是记录错误继续执行
	}

	// 获取统计信息
	stats := patentParser.GetStats()

	result := &ParseResult{
		Success:          err == nil,
		Message:          "解析完成",
		ProcessedFiles:   stats.TotalXMLFiles,
		TotalNotices:     stats.TotalNotices,
		TotalAttachments: stats.TotalAttachments,
		TotalCustomers:   0, // 现有parser中没有这个统计
		TotalAgents:      0, // 现有parser中没有这个统计
		TotalFeeRecords:  0, // 现有parser中没有这个统计
		ErrorCount:       stats.ParseFailed,
	}

	if err != nil {
		result.Success = false
		result.Message = fmt.Sprintf("解析完成，但有错误: %v", err)
	}

	log.Printf("📊 解析统计:")
	log.Printf("   处理文件数: %d", result.ProcessedFiles)
	log.Printf("   通知书数量: %d", result.TotalNotices)
	log.Printf("   附件数量: %d", result.TotalAttachments)
	log.Printf("   客户数量: %d", result.TotalCustomers)
	log.Printf("   代理人数量: %d", result.TotalAgents)
	log.Printf("   费用记录数量: %d", result.TotalFeeRecords)
	log.Printf("   错误数量: %d", result.ErrorCount)

	return result, nil
}

// ParseFromZipFile 从ZIP文件解析专利数据
func (p *PatentParserUtil) ParseFromZipFile(zipFilePath, extractDir string) (*ParseResult, error) {
	log.Printf("📦 开始处理ZIP文件: %s", zipFilePath)

	// 检查ZIP文件是否存在
	if _, err := os.Stat(zipFilePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("ZIP文件不存在: %s", zipFilePath)
	}

	// 解压ZIP文件
	err := ExtractZip(zipFilePath, extractDir)
	if err != nil {
		return nil, fmt.Errorf("解压ZIP文件失败: %v", err)
	}

	log.Printf("✅ ZIP文件解压完成，解压到: %s", extractDir)

	// 解析解压后的文件
	return p.ParseFromDirectory(extractDir)
}

// ValidateDirectory 验证目录结构
func (p *PatentParserUtil) ValidateDirectory(dir string) error {
	// 检查目录是否存在
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("目录不存在: %s", dir)
	}

	// 检查是否包含XML文件
	hasXMLFiles := false
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && (filepath.Ext(path) == ".xml" || filepath.Ext(path) == ".XML") {
			hasXMLFiles = true
			return filepath.SkipDir // 找到XML文件就可以退出了
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("遍历目录失败: %v", err)
	}

	if !hasXMLFiles {
		return fmt.Errorf("目录中没有找到XML文件")
	}

	return nil
}

// GetParseProgress 获取解析进度（简化版本，实际项目中可以实现更复杂的进度跟踪）
func (p *PatentParserUtil) GetParseProgress() map[string]interface{} {
	// 这里可以实现实时进度查询
	// 实际项目中可以使用Redis或内存存储进度信息
	return map[string]interface{}{
		"status":  "idle",
		"message": "当前没有正在执行的解析任务",
	}
}
