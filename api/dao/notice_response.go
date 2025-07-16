package dao

import (
	"encoding/json"
	"time"

	"patent-api/internal/model"
)

// NoticeResponseEN 通知书列表响应结构（英文字段）
type NoticeResponseEN struct {
	ID                uint       `json:"id"`
	NoticeNumber      string     `json:"notice_number"`
	NoticeID          string     `json:"notice_id"`
	NoticeCode        string     `json:"notice_code"`
	NoticeType        string     `json:"notice_type"`
	InventionTitle    string     `json:"invention_title"`
	SerialNumber      string     `json:"serial_number"`
	ApplicationNumber string     `json:"application_number"`
	ApplicationDate   *time.Time `json:"application_date"`
	IssueDate         *time.Time `json:"issue_date"`
	ReplyDate         *time.Time `json:"reply_date"`
	ReminderDate      *time.Time `json:"reminder_date"`     // 修改：提醒日期
	ReminderType      string     `json:"reminder_type"`     // 修改：提醒类型（缴费/答复）
	NextFeeDueDays    int        `json:"next_fee_due_days"` // 距离下一个缴费日天数
	SignatureInfo     string     `json:"signature_info"`
	RegistrationCode  string     `json:"registration_code"`
	DownloadDate      string     `json:"download_date"`
	DownloadCount     string     `json:"download_count"`
	Status            string     `json:"status"`
	IsDeleted         string     `json:"is_deleted"`
	PublicationNumber string     `json:"publication_number"`
	PublicationDate   string     `json:"publication_date"`
	ExaminationDate   string     `json:"examination_date"`
	DesignClass       string     `json:"design_class"`
	GrantNumber       string     `json:"grant_number"`
	GrantDate         string     `json:"grant_date"`
	ExportStatus      string     `json:"export_status"`
	InternalNumber    string     `json:"internal_number"`
	FirstFeeYear      string     `json:"first_fee_year"`
	SealMark          string     `json:"seal_mark"`
	ListXMLPath       string     `json:"list_xml_path"`
	DetailXMLPath     string     `json:"detail_xml_path"`
	ZipFilePath       string     `json:"zip_file_path"`
	SignatureFilePath string     `json:"signature_file_path"`

	// 新增字段
	ApplicantName string `json:"applicant_name"` // 申请人姓名
	AgentName     string `json:"agent_name"`     // 代理人姓名
	AgencyName    string `json:"agency_name"`    // 代理机构名称

	// 附件和XML信息
	Attachments     []AttachmentResponse `json:"attachments"`
	XMLFiles        []XMLFileResponse    `json:"xml_files"`
	AttachmentCount int                  `json:"attachment_count"`
	HasDetailInfo   bool                 `json:"has_detail_info"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NoticeDetailResponse 通知书详细信息响应结构（英文字段）
type NoticeDetailResponse struct {
	ID                 uint   `json:"id"`
	NoticeNumber       string `json:"notice_number"`        // 通知书编号 (TONGZHISBH)
	NoticeName         string `json:"notice_name"`          // 通知书名称
	NoticeTemplateCode string `json:"notice_template_code"` // 通知书模板代码
	PostCode           string `json:"post_code"`            // 邮编
	AddressInfo        string `json:"address_info"`         // 收件人地址
	ReceiverName       string `json:"receiver_name"`        // 收件人姓名
	NoticeSentSerial   string `json:"notice_sent_serial"`   // 发文序列号
	NoticeSentDate     string `json:"notice_sent_date"`     // 发文日期
	NoticeSentType     string `json:"notice_sent_type"`     // 发文类型
	ApplicationNumber  string `json:"application_number"`   // 申请号或专利号
	InventionTitle     string `json:"invention_title"`      // 发明创造名称
	ExaminerName       string `json:"examiner_name"`        // 审查员
	Department         string `json:"department"`           // 审查部门
	Phone              string `json:"phone"`                // 联系电话
	NoticeVersion      string `json:"notice_version"`       // 通知书版本号

	// JSON字段解析
	ApplicantInfo    []ApplicantInfo        `json:"applicant_info,omitempty"`     // 申请人信息
	PatentAgencyInfo *PatentAgencyInfo      `json:"patent_agency_info,omitempty"` // 代理机构信息
	FeeInfo          []FeeInfo              `json:"fee_info,omitempty"`           // 费用信息
	OtherInfo        map[string]interface{} `json:"other_info,omitempty"`         // 其他信息

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AttachmentResponse 附件响应结构
type AttachmentResponse struct {
	ID               uint      `json:"id"`
	AttachmentNumber string    `json:"attachment_number"`
	NoticeID         string    `json:"notice_id"`
	NoticeNumber     string    `json:"notice_number"`
	FileType         string    `json:"file_type"`
	AttachmentType   string    `json:"attachment_type"`
	FileName         string    `json:"file_name"`
	FileNumber       string    `json:"file_number"`
	CreateDate       string    `json:"create_date"`
	FileSize         string    `json:"file_size"`
	FilePath         string    `json:"file_path"`
	RelativePath     string    `json:"relative_path"`
	FileExists       bool      `json:"file_exists"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// XMLFileResponse XML文件响应结构
type XMLFileResponse struct {
	ID          uint      `json:"id"`
	XMLType     string    `json:"xml_type"`
	FilePath    string    `json:"file_path"`
	FileName    string    `json:"file_name"`
	FileSize    int64     `json:"file_size"`
	ParseStatus string    `json:"parse_status"`
	CreatedAt   time.Time `json:"created_at"`
}

// 嵌套结构体定义
type ApplicantInfo struct {
	Name     string `json:"name"`
	Sequence int    `json:"sequence"`
}

type PatentAgencyInfo struct {
	AgencyName string      `json:"agency_name"`
	AgencyCode string      `json:"agency_code"`
	Agents     []AgentInfo `json:"agents"`
}

type AgentInfo struct {
	Name     string `json:"name"`
	WorkID   string `json:"work_id"`
	Phone    string `json:"phone"`
	Sequence int    `json:"sequence"`
}

type FeeInfo struct {
	FeeType  string  `json:"fee_type"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Deadline string  `json:"deadline"`
}

// NoticeListResultEN 通知书列表结果（英文字段）
type NoticeListResultEN struct {
	List  []NoticeResponseEN `json:"list"`
	Total int64              `json:"total"`
}

// ConvertToNoticeListResponse 转换PatentNotice到英文响应结构
func ConvertToNoticeListResponse(notice model.PatentNotice, includeDetails bool) (*NoticeResponseEN, error) {
	response := &NoticeResponseEN{
		ID:                notice.ID,
		NoticeNumber:      notice.TONGZHISBH,
		NoticeID:          notice.TONGZHISID,
		NoticeCode:        notice.TONGZHISDM,
		NoticeType:        notice.TONGZHISMC,
		InventionTitle:    notice.FAMINGMC,
		SerialNumber:      notice.FAWENXLH,
		ApplicationNumber: notice.SHENQINGBH,
		ApplicationDate:   notice.SHENQINGR,
		IssueDate:         notice.FAWENRQ,
		ReplyDate:         notice.DAFURQ,
		ReminderDate:      notice.ReminderDate,
		ReminderType:      notice.ReminderType,
		NextFeeDueDays:    notice.NextFeeDueDays,
		SignatureInfo:     notice.QIANMINGXX,
		RegistrationCode:  notice.ZHUCEDM,
		DownloadDate:      notice.XIAZAIRQ,
		DownloadCount:     notice.XIAZAICS,
		Status:            notice.ZHUANGTAI,
		IsDeleted:         notice.SHIFOUSC,
		PublicationNumber: notice.GongBuH,
		PublicationDate:   notice.GongBuR,
		ExaminationDate:   notice.JinRuSSR,
		DesignClass:       notice.WaiGuanFLH,
		GrantNumber:       notice.ShouQuanGGH,
		GrantDate:         notice.ShouQuanGGR,
		ExportStatus:      notice.DaoChuZT,
		InternalNumber:    notice.NEIBUBH,
		FirstFeeYear:      notice.ShouCiNFND,
		SealMark:          notice.QIANZHANGBJ,
		ListXMLPath:       notice.ListXMLPath,
		DetailXMLPath:     notice.DetailXMLPath,
		ZipFilePath:       notice.ZipFilePath,
		SignatureFilePath: notice.SignatureFilePath,
		CreatedAt:         notice.CreatedAt,
		UpdatedAt:         notice.UpdatedAt,
	}

	return response, nil
}

// ConvertToNoticeDetailResponse 转换NoticeDetail到英文响应结构
func ConvertToNoticeDetailResponse(detail model.NoticeDetail) (*NoticeDetailResponse, error) {
	response := &NoticeDetailResponse{
		ID:                 detail.ID,
		NoticeNumber:       detail.TONGZHISBH,
		NoticeName:         detail.NoticeName,
		NoticeTemplateCode: detail.NoticeTemplateCode,
		PostCode:           detail.PostCode,
		AddressInfo:        detail.AddressInfo,
		ReceiverName:       detail.ReceiverName,
		NoticeSentSerial:   detail.NoticeSentSerial,
		NoticeSentDate:     detail.NoticeSentDate,
		NoticeSentType:     detail.NoticeSentType,
		ApplicationNumber:  detail.ApplicationNumber,
		InventionTitle:     detail.InventionTitle,
		ExaminerName:       detail.ExaminerName,
		Department:         detail.Department,
		Phone:              detail.Phone,
		NoticeVersion:      detail.NoticeVersion,
		CreatedAt:          detail.CreatedAt,
		UpdatedAt:          detail.UpdatedAt,
	}

	// 解析JSON字段
	if detail.ApplicantInfo != "" {
		if err := json.Unmarshal([]byte(detail.ApplicantInfo), &response.ApplicantInfo); err == nil {
			// 解析成功
		}
	}

	if detail.PatentAgencyInfo != "" {
		if err := json.Unmarshal([]byte(detail.PatentAgencyInfo), &response.PatentAgencyInfo); err == nil {
			// 解析成功
		}
	}

	if detail.FeeInfo != "" {
		if err := json.Unmarshal([]byte(detail.FeeInfo), &response.FeeInfo); err == nil {
			// 解析成功
		}
	}

	if detail.OtherInfo != "" {
		if err := json.Unmarshal([]byte(detail.OtherInfo), &response.OtherInfo); err == nil {
			// 解析成功
		}
	}

	return response, nil
}

// ConvertToAttachmentResponse 转换PatentAttachment到英文响应结构
func ConvertToAttachmentResponse(attachment model.PatentAttachment) (*AttachmentResponse, error) {
	response := &AttachmentResponse{
		ID:               attachment.ID,
		AttachmentNumber: attachment.FUJIANBH,
		NoticeID:         attachment.TONGZHISID,
		NoticeNumber:     attachment.TONGZHISBH,
		FileType:         attachment.WENJIANLX,
		AttachmentType:   attachment.FUJIANLX,
		FileName:         attachment.FUJIANMC,
		FileNumber:       attachment.WENJIANBH,
		CreateDate:       attachment.CHUANGJIANRQ,
		FileSize:         attachment.FUJIANDX,
		FilePath:         attachment.FilePath,
		RelativePath:     attachment.RelativePath,
		FileExists:       attachment.FileExists,
		CreatedAt:        attachment.CreatedAt,
		UpdatedAt:        attachment.UpdatedAt,
	}

	return response, nil
}

// ConvertToXMLFileResponse 转换XMLFileInfo到英文响应结构
func ConvertToXMLFileResponse(xmlFile model.XMLFileInfo) (*XMLFileResponse, error) {
	response := &XMLFileResponse{
		ID:          xmlFile.ID,
		XMLType:     string(xmlFile.XMLType),
		FilePath:    xmlFile.FilePath,
		FileName:    xmlFile.FileName,
		FileSize:    xmlFile.FileSize,
		ParseStatus: xmlFile.ParseStatus,
		CreatedAt:   xmlFile.CreatedAt,
	}

	return response, nil
}
