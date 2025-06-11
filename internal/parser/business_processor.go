package parser

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"patent-api/internal/model"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/text/encoding/simplifiedchinese"
	"gorm.io/gorm"
)

// BusinessProcessor 业务数据处理器
type BusinessProcessor struct {
	db *gorm.DB
}

// NewBusinessProcessor 创建业务处理器
func NewBusinessProcessor(db *gorm.DB) *BusinessProcessor {
	// 自动迁移业务表
	err := db.AutoMigrate(&model.PatentCustomer{}, &model.PatentAgent{}, &model.PatentBusiness{}, &model.PatentMediaFile{})
	if err != nil {
		log.Printf("业务表迁移失败: %v", err)
	}

	return &BusinessProcessor{
		db: db,
	}
}

// ProcessBusinessData 处理业务数据
func (bp *BusinessProcessor) ProcessBusinessData(baseDir string) error {
	fmt.Println("=== 开始处理业务数据 ===")

	// 1. 从现有通知书数据中提取客户和代理人信息
	err := bp.extractCustomersAndAgents(baseDir)
	if err != nil {
		return fmt.Errorf("提取客户代理人信息失败: %v", err)
	}

	// 2. 扫描并处理附件和媒体文件
	err = bp.processAttachmentsAndMedia(baseDir)
	if err != nil {
		return fmt.Errorf("处理附件媒体文件失败: %v", err)
	}

	// 3. 建立业务关系
	err = bp.buildBusinessRelationships()
	if err != nil {
		return fmt.Errorf("建立业务关系失败: %v", err)
	}

	// 4. 打印统计信息
	bp.printBusinessStats()

	fmt.Println("=== 业务数据处理完成 ===")
	return nil
}

// extractCustomersAndAgents 从通知书数据和详细XML文件中提取客户和代理人信息
func (bp *BusinessProcessor) extractCustomersAndAgents(baseDir string) error {
	fmt.Println("正在提取客户和代理人信息...")

	customerMap := make(map[string]*model.PatentCustomer)
	agentMap := make(map[string]*model.PatentAgent)

	// 遍历目录查找详细XML文件
	err := filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 只处理详细XML文件（如：GA000212995016_2000211.xml）
		if !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".xml") &&
			strings.Contains(info.Name(), "_") && !strings.HasSuffix(strings.ToLower(info.Name()), "list.xml") {

			// 读取XML文件
			content, err := ioutil.ReadFile(path)
			if err != nil {
				return nil // 跳过无法读取的文件
			}

			// 转换编码
			if len(content) > 0 {
				// 检查是否为GBK编码，如果是则转换为UTF-8
				contentStr := string(content)
				if strings.Contains(contentStr, "encoding=\"GBK\"") {
					// 使用golang.org/x/text/encoding/simplifiedchinese转换GBK到UTF-8
					decoder := simplifiedchinese.GBK.NewDecoder()
					utfContent, err := decoder.Bytes(content)
					if err == nil {
						content = utfContent
					}
				}
			}

			// 解析申请人信息
			contentStr := string(content)

			// 提取申请人
			applicantRegex := regexp.MustCompile(`<applicant_name[^>]*name="申请人名称"[^>]*>([^<]+)</applicant_name>`)
			applicantMatches := applicantRegex.FindAllStringSubmatch(contentStr, -1)
			for _, match := range applicantMatches {
				if len(match) > 1 {
					applicant := strings.TrimSpace(match[1])
					if applicant != "" && customerMap[applicant] == nil {
						customerMap[applicant] = &model.PatentCustomer{
							CustomerName: applicant,
							CustomerType: "申请人",
							ContactInfo:  "{}",
							CreatedAt:    time.Now(),
							UpdatedAt:    time.Now(),
						}
					}
				}
			}

			// 提取代理机构
			agencyRegex := regexp.MustCompile(`<agency_name[^>]*name="代理机构名称"[^>]*>([^<]+)</agency_name>`)
			agencyMatches := agencyRegex.FindAllStringSubmatch(contentStr, -1)
			for _, match := range agencyMatches {
				if len(match) > 1 {
					agency := strings.TrimSpace(match[1])
					if agency != "" && customerMap[agency] == nil {
						customerMap[agency] = &model.PatentCustomer{
							CustomerName: agency,
							CustomerType: "代理机构",
							ContactInfo:  "{}",
							CreatedAt:    time.Now(),
							UpdatedAt:    time.Now(),
						}
					}
				}
			}

			// 提取代理人
			agentRegex := regexp.MustCompile(`<agent_name[^>]*name="代理人姓名"[^>]*>([^<]+)</agent_name>`)
			agentMatches := agentRegex.FindAllStringSubmatch(contentStr, -1)
			for _, match := range agentMatches {
				if len(match) > 1 {
					agent := strings.TrimSpace(match[1])
					if agent != "" && agentMap[agent] == nil {
						agentMap[agent] = &model.PatentAgent{
							AgentName:             agent,
							AgentCode:             "",
							AgencyName:            "",
							CustomerRelationships: "{}",
							CreatedAt:             time.Now(),
							UpdatedAt:             time.Now(),
						}
					}
				}
			}
		}

		return nil
	})

	if err != nil {
		return err
	}

	// 保存客户信息
	for _, customer := range customerMap {
		var existing model.PatentCustomer
		result := bp.db.Where("customer_name = ?", customer.CustomerName).First(&existing)
		if result.Error == gorm.ErrRecordNotFound {
			bp.db.Create(customer)
		}
	}

	// 保存代理人信息
	for _, agent := range agentMap {
		var existing model.PatentAgent
		result := bp.db.Where("agent_name = ?", agent.AgentName).First(&existing)
		if result.Error == gorm.ErrRecordNotFound {
			bp.db.Create(agent)
		}
	}

	fmt.Printf("提取了 %d 个客户，%d 个代理人\n", len(customerMap), len(agentMap))
	return nil
}

// processAttachmentsAndMedia 处理附件和媒体文件
func (bp *BusinessProcessor) processAttachmentsAndMedia(baseDir string) error {
	fmt.Println("正在扫描附件和媒体文件...")

	err := filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录
		if info.IsDir() {
			return nil
		}

		// 获取相对路径
		relPath, _ := filepath.Rel(baseDir, path)
		pathParts := strings.Split(relPath, string(os.PathSeparator))
		if len(pathParts) < 2 {
			return nil
		}

		tongzhisbh := pathParts[0]
		fileName := info.Name()
		fileExt := strings.ToLower(filepath.Ext(fileName))

		// 跳过XML文件（已经处理过了）
		if fileExt == ".xml" {
			return nil
		}

		// 确定文件类型和媒体类型
		var mediaType string
		switch fileExt {
		case ".tif", ".tiff", ".jpg", ".jpeg", ".png", ".gif", ".bmp":
			mediaType = "IMAGE"
		case ".pdf":
			mediaType = "DOCUMENT"
		case ".zip", ".rar", ".7z":
			mediaType = "ARCHIVE"
		case ".txt":
			if strings.Contains(fileName, "签名") || strings.Contains(fileName, "QIANMING") {
				mediaType = "SIGNATURE"
			} else {
				mediaType = "DOCUMENT"
			}
		default:
			mediaType = "OTHER"
		}

		// 创建媒体文件记录
		mediaFile := model.PatentMediaFile{
			Tongzhisbh: tongzhisbh,
			FileName:   fileName,
			FilePath:   relPath,
			FileType:   fileExt,
			FileSize:   info.Size(),
			MediaType:  mediaType,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}

		// 检查是否已存在
		var existing model.PatentMediaFile
		result := bp.db.Where("tongzhisbh = ? AND file_name = ?", tongzhisbh, fileName).First(&existing)
		if result.Error == gorm.ErrRecordNotFound {
			bp.db.Create(&mediaFile)
		}

		// 如果是具体的附件文件，也创建附件记录
		if mediaType == "IMAGE" || mediaType == "DOCUMENT" {
			attachment := model.PatentAttachment{
				TONGZHISBH:   tongzhisbh,
				FUJIANMC:     fileName,
				WENJIANLX:    mediaType,
				FUJIANLX:     fileExt,
				FUJIANDX:     fmt.Sprintf("%d", info.Size()),
				RelativePath: relPath,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}

			var existingAttachment model.PatentAttachment
			result := bp.db.Where("tongzhisbh = ? AND fujianmc = ?", tongzhisbh, fileName).First(&existingAttachment)
			if result.Error == gorm.ErrRecordNotFound {
				bp.db.Create(&attachment)
			}
		}

		return nil
	})

	return err
}

// buildBusinessRelationships 建立业务关系
func (bp *BusinessProcessor) buildBusinessRelationships() error {
	fmt.Println("正在建立业务关系...")

	var notices []model.PatentNotice
	err := bp.db.Find(&notices).Error
	if err != nil {
		return err
	}

	for _, notice := range notices {
		// 暂时跳过业务关系建立，因为model.PatentNotice的字段定义需要确认
		_ = notice
		fmt.Printf("处理通知书: %s\n", notice.TONGZHISBH)
	}

	return nil
}

// printBusinessStats 打印业务统计信息
func (bp *BusinessProcessor) printBusinessStats() {
	var customerCount, agentCount, businessCount, mediaCount, attachmentCount int64

	bp.db.Model(&model.PatentCustomer{}).Count(&customerCount)
	bp.db.Model(&model.PatentAgent{}).Count(&agentCount)
	bp.db.Model(&model.PatentBusiness{}).Count(&businessCount)
	bp.db.Model(&model.PatentMediaFile{}).Count(&mediaCount)
	bp.db.Model(&model.PatentAttachment{}).Count(&attachmentCount)

	fmt.Printf("\n=== 业务数据统计 ===\n")
	fmt.Printf("客户记录: %d\n", customerCount)
	fmt.Printf("代理人记录: %d\n", agentCount)
	fmt.Printf("业务关系: %d\n", businessCount)
	fmt.Printf("媒体文件: %d\n", mediaCount)
	fmt.Printf("附件记录: %d\n", attachmentCount)
	fmt.Printf("===================\n")
}
