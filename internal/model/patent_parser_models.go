package model

import (
	"encoding/xml"
	"time"
)

// XML解析专用结构体 - 不与model包冲突

// PatentListXML 专利列表XML结构
type PatentListXML struct {
	XMLName     xml.Name `xml:"data-bus"`
	Fawenxlh    string   `xml:"FAWENXLH"`
	Tongzhisid  string   `xml:"TONGZHISID"`
	Qianzhangbj string   `xml:"QIANZHANGBJ"`
	TongzhiInfo struct {
		Qianmingxx struct {
			Qianmingxx string `xml:"QIANMINGXX"`
		} `xml:"QIANMINGXX"`
		Shuxingxx struct {
			Anjuanh     string `xml:"ANJUANH"`
			Shenqingr   string `xml:"SHENQINGR"`
			Faminglx    string `xml:"FAMINGLX"`
			Zipbid      string `xml:"ZIPBID"`
			Tongzhisbm  string `xml:"TONGZHISBM"`
			Tongzhismc  string `xml:"TONGZHISMC"`
			Fawenr      string `xml:"FAWENR"`
			Shenqingh   string `xml:"SHENQINGH"`
			Famingmc    string `xml:"FAMINGMC"`
			Qixian      string `xml:"QIXIAN"`
			Neibubh     string `xml:"NEIBUBH"`
			ShoucinfoNd string `xml:"SHOUCINF_ND"`
		} `xml:"SHUXINGXX"`
	} `xml:"TONGZHISXJ"`
	FujianList []PatentFujian `xml:"WJFJXX>WJFJ"`
}

// PatentFujian 专利附件结构
type PatentFujian struct {
	Wenjianmc   string `xml:"WENJIANMC"`
	Wenjianys   string `xml:"WENJIANYS"`
	Wenjianlx   string `xml:"WENJIANLX"`
	Wenjianlxdm string `xml:"WENJIANLXDM"`
	Wenjiandx   string `xml:"WENJIANDX"`
	Wenjianpath string `xml:"WENJIANPATH"`
}

// PatentDetailXML 原有的详情XML格式
type PatentDetailXML struct {
	XMLName    xml.Name         `xml:"root"`
	Shenqingr  PatentShenqingr  `xml:"SHENQINGR"`
	Dailir     PatentDailir     `xml:"DAILIR"`
	Additional PatentAdditional `xml:"ADDITIONAL"`
}

// PatentNoticeDetailXML 通知书详情XML格式
type PatentNoticeDetailXML struct {
	XMLName           xml.Name `xml:"cn_notice_info"`
	NoticeName        string   `xml:"notice_name"`
	ApplicationNumber string   `xml:"application_number"`
	InventionTitle    string   `xml:"invention_title"`
	NoticeInfo        struct {
		NoticeSentSerial string `xml:"notice_sent_serial"`
		NoticeSentDate   string `xml:"notice_sent_date"`
		NoticeSentType   string `xml:"notice_sent_type"`
	} `xml:"notice_sent"`
	ApplicantInfo struct {
		ApplicantNames []struct {
			Name string `xml:",chardata"`
			Seq  string `xml:"seq,attr"`
		} `xml:"applicant_name"`
	} `xml:"applicant_info"`
	PatentAgency struct {
		AgencyName string `xml:"agency_name"`
		AgencyCode string `xml:"agency_code"`
		AgentInfos []struct {
			AgentName   string `xml:"agent_name"`
			AgentWorkid string `xml:"agent_workid"`
			AgentPhone  string `xml:"agent_phone"`
			Seq         string `xml:"seq,attr"`
		} `xml:"agent_info"`
	} `xml:"patent_agency"`
}

// PatentShenqingr 申请人结构
type PatentShenqingr struct {
	Name string `xml:",chardata"`
}

// PatentDailir 代理人结构
type PatentDailir struct {
	Name string `xml:",chardata"`
}

// PatentAdditional 附加信息结构
type PatentAdditional struct {
	Key   string `xml:",attr"`
	Value string `xml:",chardata"`
}

// PatentParseStats 解析统计
type PatentParseStats struct {
	TotalXMLFiles    int `json:"total_xml_files"`
	ParseSuccess     int `json:"parse_success"`
	ParseFailed      int `json:"parse_failed"`
	TotalNotices     int `json:"total_notices"`
	TotalAttachments int `json:"total_attachments"`
	TotalDetails     int `json:"total_details"`
}

// NextFeeInfo 下次费用信息
type NextFeeInfo struct {
	Year    int       `json:"year"`
	Amount  float64   `json:"amount"`
	DueDate time.Time `json:"due_date"`
}
