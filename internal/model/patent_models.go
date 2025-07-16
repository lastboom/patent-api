package model

import (
	"encoding/xml"
	"time"
)

// NoticeType 通知书类型
type NoticeType string

const (
	NoticeTypeListXML   NoticeType = "list"   // list.xml基本信息
	NoticeTypeDetailXML NoticeType = "detail" // 具体通知书XML
)

// PatentNotice 专利通知书信息表 (统一的通知书表)
type PatentNotice struct {
	ID             uint       `gorm:"primaryKey;autoIncrement"`
	TONGZHISBH     string     `gorm:"column:tongzhisbh;index;size:100;comment:通知书编号"` // 通知书编号，允许重复
	TONGZHISID     string     `gorm:"column:tongzhisid;index;size:100;comment:通知书ID"` // 从XML获取
	TONGZHISDM     string     `gorm:"column:tongzhisdm;size:50;comment:通知书代码"`        // 对应数据库字段
	TONGZHISMC     string     `gorm:"column:tongzhismc;size:255;comment:通知书名称"`       // 对应数据库字段
	FAMINGMC       string     `gorm:"column:famingmc;size:500;comment:发明名称"`
	FAWENXLH       string     `gorm:"column:fawenxlh;size:100;comment:发文序列号"`
	SHENQINGBH     string     `gorm:"column:shenqingbh;size:100;comment:申请编号"` // 申请号
	SHENQINGR      *time.Time `gorm:"column:shenqingr;comment:申请日期"`           // 新增：申请日期
	FAWENRQ        *time.Time `gorm:"column:fawenrq;comment:发文日期"`
	DAFURQ         *time.Time `gorm:"column:dafurq;comment:答复日期"`
	ReminderDate   *time.Time `gorm:"column:reminder_date;comment:提醒日期"`                                    // 修改：提醒日期
	ReminderType   string     `gorm:"column:reminder_type;size:50;comment:提醒类型"`                            // 修改：提醒类型（缴费/答复）
	NextFeeDueDays int        `gorm:"column:next_fee_due_days;comment:距离下一个缴费日天数" json:"next_fee_due_days"` // 新增：距离下一个缴费日天数
	QIANMINGXX     string     `gorm:"column:qianmingxx;type:text;comment:签名信息"`
	ZHUCEDM        string     `gorm:"column:zhucedm;size:100;comment:注册代码"`
	XIAZAIRQ       string     `gorm:"column:xiazairq;size:100;comment:下载日期"`
	XIAZAICS       string     `gorm:"column:xiazaics;size:100;comment:下载次数"`
	ZHUANGTAI      string     `gorm:"column:zhuangtai;size:100;comment:状态"`
	SHIFOUSC       string     `gorm:"column:shifousc;size:100;comment:是否删除"`
	GongBuH        string     `gorm:"column:gongbuh;size:100;comment:公布号"`
	GongBuR        string     `gorm:"column:gongbur;size:100;comment:公布日"`
	JinRuSSR       string     `gorm:"column:jinrussr;size:100;comment:进入实审日"`
	WaiGuanFLH     string     `gorm:"column:waiguanflh;size:100;comment:外观分类号"`
	ShouQuanGGH    string     `gorm:"column:shouquanggh;size:100;comment:授权公告号"`
	ShouQuanGGR    string     `gorm:"column:shouquanggr;size:100;comment:授权公告日"`
	DaoChuZT       string     `gorm:"column:daochuzt;size:100;comment:导出状态"`
	NEIBUBH        string     `gorm:"column:neibubh;size:100;comment:内部编号"`
	ShouCiNFND     string     `gorm:"column:shoucinf_nd;size:20;comment:首次年费年度"`
	QIANZHANGBJ    string     `gorm:"column:qianzhangbj;size:100;comment:签章标记"`

	// XML文件路径信息
	ListXMLPath       string `gorm:"column:list_xml_path;size:500;comment:list.xml文件路径"`
	DetailXMLPath     string `gorm:"column:detail_xml_path;size:500;comment:详细XML文件路径"`
	ZipFilePath       string `gorm:"column:zip_file_path;size:500;comment:ZIP文件路径"`
	SignatureFilePath string `gorm:"column:signature_file_path;size:500;comment:签名文件路径"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (PatentNotice) TableName() string {
	return "patent_notices"
}

// PatentAttachment 专利附件信息表 (统一的附件表)
type PatentAttachment struct {
	ID           uint   `gorm:"primaryKey;autoIncrement"`
	FUJIANBH     string `gorm:"column:fujianbh;uniqueIndex;size:255;comment:附件编号"` // 主键，对应数据库
	TONGZHISID   string `gorm:"column:tongzhisid;index;size:100;comment:通知书ID"`    // 外键关联PatentNotice，使用TONGZHISID作为唯一标识
	TONGZHISBH   string `gorm:"column:tongzhisbh;index;size:100;comment:通知书编号"`    // 保留编号字段用于显示
	WENJIANLX    string `gorm:"column:wenjianlx;size:50;comment:文件类型"`
	FUJIANLX     string `gorm:"column:fujianlx;size:50;comment:附件类型"`
	FUJIANMC     string `gorm:"column:fujianmc;size:500;comment:附件名称"`
	WENJIANBH    string `gorm:"column:wenjianbh;size:255;comment:文件编号"`
	CHUANGJIANRQ string `gorm:"column:chuangjianrq;size:100;comment:创建日期"`
	FUJIANDX     string `gorm:"column:fujiandx;size:255;comment:附件大小"`

	// 文件路径信息
	FilePath     string `gorm:"column:file_path;size:1000;comment:附件文件完整路径"`
	RelativePath string `gorm:"column:relative_path;size:1000;comment:相对路径"`
	FileExists   bool   `gorm:"column:file_exists;default:false;comment:文件是否存在"`
	TifFilePaths string `gorm:"column:tif_file_paths;type:text;comment:TIF文件路径列表(JSON)"` // 新增字段

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (PatentAttachment) TableName() string {
	return "patent_attachments"
}

// NoticeDetail 通知书详细信息 (解析自具体的通知书XML)
type NoticeDetail struct {
	ID                 uint   `gorm:"primaryKey;autoIncrement"`
	TONGZHISBH         string `gorm:"column:tongzhisbh;index;size:100;comment:通知书编号"` // 外键关联PatentNotice
	NoticeName         string `gorm:"column:notice_name;size:255;comment:通知书名称"`
	NoticeTemplateCode string `gorm:"column:notice_template_code;size:50;comment:通知书模板代码"`
	PostCode           string `gorm:"column:postcode;size:20;comment:邮编"`
	AddressInfo        string `gorm:"column:address_info;size:1000;comment:收件人地址"`
	ReceiverName       string `gorm:"column:receiver_name;size:255;comment:收件人姓名"`
	NoticeSentSerial   string `gorm:"column:notice_sent_serial;size:100;comment:发文序列号"`
	NoticeSentDate     string `gorm:"column:notice_sent_date;size:20;comment:发文日期"`
	NoticeSentType     string `gorm:"column:notice_sent_type;size:20;comment:发文类型"`
	ApplicationNumber  string `gorm:"column:application_number;size:100;comment:申请号或专利号"`
	InventionTitle     string `gorm:"column:invention_title;size:500;comment:发明创造名称"`
	ApplicantInfo      string `gorm:"column:applicant_info;type:text;comment:申请人信息(JSON)"`
	PatentAgencyInfo   string `gorm:"column:patent_agency_info;type:text;comment:代理机构信息(JSON)"`
	FeeInfo            string `gorm:"column:fee_info;type:text;comment:费用信息(JSON)"`
	ExaminerName       string `gorm:"column:examiner_name;size:100;comment:审查员"`
	Department         string `gorm:"column:department;size:255;comment:审查部门"`
	Phone              string `gorm:"column:phone;size:50;comment:联系电话"`
	NoticeVersion      string `gorm:"column:notice_version;size:50;comment:通知书版本号"`
	OtherInfo          string `gorm:"column:other_info;type:text;comment:其他信息(JSON)"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (NoticeDetail) TableName() string {
	return "notice_details"
}

// XMLFileInfo XML文件信息追踪表
type XMLFileInfo struct {
	ID          uint       `gorm:"primaryKey;autoIncrement"`
	TONGZHISID  string     `gorm:"column:tongzhisid;index;size:100;comment:通知书ID"`
	XMLType     NoticeType `gorm:"column:xml_type;size:20;comment:XML类型"`
	FilePath    string     `gorm:"column:file_path;size:1000;comment:XML文件路径"`
	FileName    string     `gorm:"column:file_name;size:255;comment:文件名"`
	FileSize    int64      `gorm:"column:file_size;comment:文件大小"`
	ParseStatus string     `gorm:"column:parse_status;size:20;comment:解析状态"`
	ParseError  string     `gorm:"column:parse_error;type:text;comment:解析错误信息"`
	ParsedAt    *time.Time `gorm:"column:parsed_at;comment:解析时间"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (XMLFileInfo) TableName() string {
	return "xml_file_infos"
}

// XML解析结构体 - List XML
type ListXMLDataV2 struct {
	XMLName    xml.Name `xml:"data-bus"`
	FAWENXLH   string   `xml:"FAWENXLH"`
	TONGZHISID string   `xml:"TONGZHISID"`
	TONGZHISXJ struct {
		QIANMINGXX struct {
			QIANMINGXX string `xml:"QIANMINGXX"`
		} `xml:"QIANMINGXX"`
		SHUXINGXX struct {
			ANJUANH     string `xml:"ANJUANH"`
			DMHFLAG     string `xml:"DMHFLAG"`
			SHENQINGR   string `xml:"SHENQINGR"`   // 申请日期
			FAMINGLX    string `xml:"FAMINGLX"`    // 发明类型
			ZIPBID      string `xml:"ZIPBID"`      // ZIP包ID
			TONGZHISBM  string `xml:"TONGZHISBM"`  // 通知书编码
			TONGZHISMC  string `xml:"TONGZHISMC"`  // 通知书名称
			FAWENR      string `xml:"FAWENR"`      // 发文日期
			SHENQINGH   string `xml:"SHENQINGH"`   // 申请号
			FAMINGMC    string `xml:"FAMINGMC"`    // 发明名称
			QIXIAN      string `xml:"QIXIAN"`      // 期限
			ADDRESSINFO string `xml:"ADDRESSINFO"` // 地址信息
			NEIBUBH     string `xml:"NEIBUBH"`     // 内部编号
		} `xml:"SHUXINGXX"`
		FUJIANLB struct {
			FUJIAN []struct {
				WENJIANMC string `xml:"WENJIANMC"` // 文件名称
				WENJIANMS string `xml:"WENJIANMS"` // 文件描述
				YEWULX    string `xml:"YEWULX"`    // 业务类型
			} `xml:"FUJIAN"`
		} `xml:"FUJIANLB"`
		ADDITIONAL struct {
			GONGBUH  string `xml:"GONGBUH"`  // 公布号
			GONGBUR  string `xml:"GONGBUR"`  // 公布日
			JINRUSSR string `xml:"JINRUSSR"` // 进入实审日
		} `xml:"ADDITIONAL"`
	} `xml:"TONGZHISXJ"`
}

// XML解析结构体 - Detail XML
type DetailXMLData struct {
	XMLName    xml.Name `xml:"cn_notice_info"`
	NoticeName struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"notice_name"`
	PostCode struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"postcode"`
	AddressInfo struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"address_info"`
	ReceiverName struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"receiver_name"`
	NoticeSent struct {
		Name             string `xml:"name,attr"`
		NoticeSentSerial struct {
			Text string `xml:",chardata"`
			Name string `xml:"name,attr"`
		} `xml:"notice_sent_serial"`
		NoticeSentDate struct {
			Text string `xml:",chardata"`
			Name string `xml:"name,attr"`
		} `xml:"notice_sent_date"`
		NoticeSentType struct {
			Text string `xml:",chardata"`
			Name string `xml:"name,attr"`
		} `xml:"notice_sent_type"`
	} `xml:"notice_sent"`
	ApplicationNumber struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"application_number"`
	ApplicantInfo struct {
		Name          string `xml:"name,attr"`
		ApplicantName []struct {
			Text string `xml:",chardata"`
			Name string `xml:"name,attr"`
			Seq  string `xml:"seq,attr"`
		} `xml:"applicant_name"`
	} `xml:"applicant_info"`
	InventionTitle struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"invention_title"`
	PatentAgency struct {
		Name       string `xml:"name,attr"`
		AgencyName struct {
			Text string `xml:",chardata"`
			Name string `xml:"name,attr"`
		} `xml:"agency_name"`
		AgencyCode struct {
			Text string `xml:",chardata"`
			Name string `xml:"name,attr"`
		} `xml:"agency_code"`
		AgentInfo []struct {
			Name      string `xml:"name,attr"`
			Seq       string `xml:"seq,attr"`
			AgentName struct {
				Text string `xml:",chardata"`
				Name string `xml:"name,attr"`
			} `xml:"agent_name"`
			AgentWorkid struct {
				Text string `xml:",chardata"`
				Name string `xml:"name,attr"`
			} `xml:"agent_workid"`
			AgentPhone struct {
				Text string `xml:",chardata"`
				Name string `xml:"name,attr"`
			} `xml:"agent_phone"`
		} `xml:"agent_info"`
	} `xml:"patent_agency"`
	ExaminerName struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"examiner_name"`
	Department struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"department"`
	Phone struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"phone"`
	NoticeTemplateCode struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"notice_template_code"`
	NoticeVersion struct {
		Text string `xml:",chardata"`
		Name string `xml:"name,attr"`
	} `xml:"notice_version"`
	// 其他动态字段可以用interface{}处理
	OtherFields map[string]interface{} `xml:"-"` // 用于存储其他未定义的字段
}

// PatentCustomer 客户信息表
type PatentCustomer struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CustomerName string    `gorm:"column:customer_name;size:255;index;comment:客户名称" json:"customer_name"`
	CustomerType string    `gorm:"column:customer_type;size:50;comment:客户类型" json:"customer_type"`
	ContactInfo  string    `gorm:"column:contact_info;type:text;comment:联系信息" json:"contact_info"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (PatentCustomer) TableName() string {
	return "patent_customers"
}

// PatentAgent 代理人信息表
type PatentAgent struct {
	ID                    uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	AgentName             string    `gorm:"column:agent_name;size:255;index;comment:代理人姓名" json:"agent_name"`
	AgentCode             string    `gorm:"column:agent_code;size:100;comment:代理人编码" json:"agent_code"`
	AgencyName            string    `gorm:"column:agency_name;size:255;comment:代理机构名称" json:"agency_name"`
	CustomerRelationships string    `gorm:"column:customer_relationships;type:text;comment:客户关系信息JSON" json:"customer_relationships"`
	CreatedAt             time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (PatentAgent) TableName() string {
	return "patent_agents"
}

// PatentBusiness 业务关系表
type PatentBusiness struct {
	ID               uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Tongzhisbh       string    `gorm:"column:tongzhisbh;size:255;index;comment:通知书编号" json:"tongzhisbh"`
	CustomerID       uint      `gorm:"column:customer_id;index;comment:客户ID" json:"customer_id"`
	AgentID          uint      `gorm:"column:agent_id;index;comment:代理人ID" json:"agent_id"`
	RelationshipType string    `gorm:"column:relationship_type;size:50;comment:关系类型" json:"relationship_type"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (PatentBusiness) TableName() string {
	return "patent_business"
}

// PatentMediaFile 媒体文件表
type PatentMediaFile struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Tongzhisbh string    `gorm:"column:tongzhisbh;size:255;index;comment:通知书编号" json:"tongzhisbh"`
	FileName   string    `gorm:"column:file_name;size:500;comment:文件名" json:"file_name"`
	FilePath   string    `gorm:"column:file_path;size:1000;comment:文件路径" json:"file_path"`
	FileType   string    `gorm:"column:file_type;size:50;comment:文件类型" json:"file_type"`
	FileSize   int64     `gorm:"column:file_size;comment:文件大小" json:"file_size"`
	MediaType  string    `gorm:"column:media_type;size:50;comment:媒体类型" json:"media_type"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (PatentMediaFile) TableName() string {
	return "patent_media_files"
}

// 用户管理和认证相关模型

// User 用户表
type User struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Username    string     `json:"username" gorm:"uniqueIndex;not null;size:50"`
	Email       string     `json:"email" gorm:"uniqueIndex;not null;size:100"`
	Password    string     `json:"-" gorm:"not null;size:255"` // 不在JSON中返回密码
	RealName    string     `json:"real_name" gorm:"size:100"`
	Phone       string     `json:"phone" gorm:"size:20"`
	Role        UserRole   `json:"role" gorm:"not null;default:'user'"`
	Status      UserStatus `json:"status" gorm:"not null;default:'active'"`
	Avatar      string     `json:"avatar" gorm:"size:255"`
	LastLoginAt *time.Time `json:"last_login_at"`
	LastLoginIP string     `json:"last_login_ip" gorm:"size:45"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// UserRole 用户角色枚举
type UserRole string

const (
	RoleAdmin UserRole = "admin" // 超级管理员
	RoleUser  UserRole = "user"  // 普通管理员
)

// UserStatus 用户状态枚举
type UserStatus string

const (
	StatusActive   UserStatus = "active"   // 激活
	StatusInactive UserStatus = "inactive" // 未激活
	StatusBlocked  UserStatus = "blocked"  // 已封禁
)

// UserSession 用户会话表
type UserSession struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"not null;index"`
	Token     string    `json:"token" gorm:"uniqueIndex;not null;size:255"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null"`
	IPAddress string    `json:"ip_address" gorm:"size:45"`
	UserAgent string    `json:"user_agent" gorm:"size:500"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联
	User User `json:"user" gorm:"foreignKey:UserID"`
}

// UserLoginLog 用户登录日志表
type UserLoginLog struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"user_id" gorm:"not null;index"`
	Username   string    `json:"username" gorm:"size:50"`
	IPAddress  string    `json:"ip_address" gorm:"size:45"`
	UserAgent  string    `json:"user_agent" gorm:"size:500"`
	LoginTime  time.Time `json:"login_time" gorm:"not null"`
	Success    bool      `json:"success" gorm:"not null"`
	FailReason string    `json:"fail_reason" gorm:"size:255"`
	CreatedAt  time.Time `json:"created_at"`

	// 关联
	User User `json:"user" gorm:"foreignKey:UserID"`
}

// Permission 权限表
type Permission struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"uniqueIndex;not null;size:100"`
	Code        string    `json:"code" gorm:"uniqueIndex;not null;size:50"`
	Description string    `json:"description" gorm:"size:255"`
	Module      string    `json:"module" gorm:"size:50"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// RolePermission 角色权限关联表
type RolePermission struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Role         UserRole  `json:"role" gorm:"not null"`
	PermissionID uint      `json:"permission_id" gorm:"not null"`
	CreatedAt    time.Time `json:"created_at"`

	// 关联
	Permission Permission `json:"permission" gorm:"foreignKey:PermissionID"`
}

// TableName 设置表名
func (User) TableName() string {
	return "users"
}

func (UserSession) TableName() string {
	return "user_sessions"
}

func (UserLoginLog) TableName() string {
	return "user_login_logs"
}

func (Permission) TableName() string {
	return "permissions"
}

func (RolePermission) TableName() string {
	return "role_permissions"
}
