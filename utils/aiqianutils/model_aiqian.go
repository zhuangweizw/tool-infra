package aiqianutils

import "gitlab.richmall.com.cn/tool/infra/utils/aiqianutils/config"

const (
// host = "https://prev.asign.cn/" //测试环境 "https://oapi.asign.cn/" //正式环境
// //host       = "https://oapi.asign.cn/" //正式环境
// appId      = "191137504"
// privateKey = "MIIBUwIBADANBgkqhkiG9w0BAQEFAASCAT0wggE5AgEAAkEAmt2jO6Z5uwRFM+bdRBXoHcjpdWpUDvwI05py3kZvfcg7ahUJkz4cQvCUaLVMFvH4LyefiA5ER2q7S87653yYMQIDAQABAkBzD4Eb7JA89utDqJ902qHen0t1RU6242LbdMErjEGBvXjzOvLpigUaB8gSR+o1r+damPQJdZWbR4+8EBvK1FORAiEA9EgQVjzmhFXEjsCLo/gWlbnjQhyByV7ZEotosBlm/bsCIQCiS32HTC4AwvBT1gzyr11zWmjxizYtYwV6NryvUE1tAwIgQjh+5UHhI6K0hBZCRJLuXGxl5PghXtttcQ+Fs6dPOh0CIGAq/10WpQPKf4IOCmobw/JAloLajOXkETDUEoaHvPllAiAsYPUVC4fmNW53YeDJiCcQ9yl/WbH6mktfzVl011KBcA=="
// publicKey  = "MFwwDQYJKoZIhvcNAQEBBQADSwAwSAJBALwxjHOCmoY9N5h+uhWYdmES4920yTvWUERtkz+ac8KZF2dVgC5QaWZhmEz/nw27Ln6AP90ZCMPi+iNF1m9mhNECAwEAAQ=="
)

var (
	host       string
	appId      string
	privateKey string
	publicKey  string
)

type AiqianConfig struct {
	Host       string
	AppId      string
	PrivateKey string
	PublicKey  string
}

func InitService(aconfig *AiqianConfig) {
	//result := acaches.GetAiQianConfig()

	// 动态赋值给变量
	host = aconfig.Host
	appId = aconfig.AppId
	privateKey = aconfig.PrivateKey
	publicKey = aconfig.PublicKey

	config := config.GetInitConfig()
	config.SetHost(host)
	config.SetAppId(appId)
	config.SetPrivateKey(privateKey)

}

// 个人用户实名认证
type CreatePersonalAccountRequest struct {
	AuthTypeList   []int  `json:"authTypeList,omitempty"`   // 可选：选择显示给用户的页面认证方式
	RealName       string `json:"realName"`                 // 用户姓名
	IdCardNo       string `json:"idCardNo"`                 // 身份证号
	Mobile         string `json:"mobile"`                   // 手机号码
	BankCard       string `json:"bankCard"`                 // 银行卡号
	RedirectUrl    string `json:"redirectUrl"`              // 认证完成后同步重定向的H5页面地址
	NotifyUrl      string `json:"notifyUrl"`                // 认证完成后异步通知地址
	BizId          string `json:"bizId"`                    // 自定义业务编号
	FaceAuthMode   int    `json:"faceAuthMode,omitempty"`   // 人脸识别方式
	Resubmit       int    `json:"resubmit,omitempty"`       // 认证失败后是否允许重新提交
	ShowResult     int    `json:"showResult,omitempty"`     // 认证结束后是否展示结果页
	MobileRequired int    `json:"mobileRequired,omitempty"` // 是否采集签约手机号
	IsIframe       int    `json:"isIframe,omitempty"`       // 是否使用IFrame框架
	IsNotice       int    `json:"isNotice,omitempty"`       // 是否将认证链接以短信形式通知用户
	NoticeMobile   string `json:"noticeMobile,omitempty"`   // 通知手机号
	NeedSignPwd    int    `json:"needSignPwd,omitempty"`    // 是否采集签约密码
}

type CreatePersonalAccountAuthResponse struct {
	Code      int                       `json:"code"`
	Msg       string                    `json:"msg"`
	Data      CreatePersonalAccountData `json:"data"`
	RequestId string                    `json:"requestId"`
}

type CreatePersonalAccountData struct {
	Result      float64 `json:"result"`   // 认证结果： 0.未认证 1.认证成功 2.认证失败
	SerialNo    string  `json:"serialNo"` //认证流水号
	Type        string  `json:"type"`     //认证类型
	FaceUrl     string  `json:"faceUrl"`  //认证链接
	IdentifyUrl string  `json:"identifyUrl"`
	Process     string  `json:"process"`
}

// 创建对应账号
type AddPersonalUserRequest struct {
	Account         string `json:"account"`                   // 用户唯一识别码（如证件号、手机号等）
	SerialNo        string `json:"serialNo,omitempty"`        // 实名认证流水号（可选）
	Name            string `json:"name,omitempty"`            // 用户姓名（可选）
	IdCard          string `json:"idCard,omitempty"`          // 身份证号（可选）
	IdCardType      int    `json:"idCardType,omitempty"`      // 证件类型，默认为1（可选）
	Mobile          string `json:"mobile,omitempty"`          // 手机号码（可选）
	SignPwd         string `json:"signPwd,omitempty"`         // 签约密码（可选）
	IsSignPwdNotice int    `json:"isSignPwdNotice,omitempty"` // 是否通知签约密码（可选）
	IsNotice        int    `json:"isNotice,omitempty"`        // 是否发短信通知（可选）
	SealPic         string `json:"sealPic,omitempty"`         // 印模图片（可选）
}

type AddPersonalUserResponse struct {
	Code int                 `json:"code"` // 响应码
	Msg  string              `json:"msg"`  // 响应信息
	Data AddPersonalUserData `json:"data"` // 响应数据
}

// 响应数据结构体
type AddPersonalUserData struct {
	SealNo string `json:"sealNo"` // 生成默认印章编号
}

// 查询个人用户信息，三选一
type GetPersonalAccountRequest struct {
	Account    string `json:"account,omitempty"`    // 	用户唯一识别码
	CreditCode string `json:"creditCode,omitempty"` //	社会统一信用代码
	IdCard     string `json:"idCard,omitempty"`     //	证件号码
}

type GetPersonalAccountResponse struct {
	Code int                      `json:"code"` // 响应码
	Msg  string                   `json:"msg"`  // 响应消息
	Data []GetPersonalAccountData `json:"data"` // 数据部分
}

type GetPersonalAccountData struct {
	Account      string `json:"account"`      // 账户
	Name         string `json:"name"`         // 姓名
	IdCard       string `json:"idCard"`       // 身份证号
	Mobile       string `json:"mobile"`       // 手机号码
	Email        string `json:"email"`        // 邮箱
	UserType     int    `json:"userType"`     // 用户类型
	CreditCode   string `json:"creditCode"`   // 社会统一信用代码
	BankCard     string `json:"bankCard"`     // 银行卡号
	PortVersion  int    `json:"portVersion"`  // 端口版本
	IdentifyType int    `json:"identifyType"` // 身份认证类型
	AuthType     int    `json:"authType"`     // 认证方式
	CreateTime   string `json:"createTime"`   // 创建时间
	IdentifyTime string `json:"identifyTime"` // 身份认证时间
	Status       int    `json:"status"`       // 状态
	SerialNo     string `json:"serialNo"`     // 序列号
}

// 企业实名认证
type CreateEnterpriseAccountRequest struct {
	AuthTypeList        []int    `json:"authTypeList,omitempty"`        // 选择显示给办理人的页面认证方式，可自由搭配
	CompanyAuthTypeList []int    `json:"companyAuthTypeList,omitempty"` // 选择显示的公司认证方式，可自由搭配
	CompanyName         string   `json:"companyName"`                   // 预填企业名称
	CreditCode          string   `json:"creditCode"`                    // 预填社会统一信用代码号
	LegalPersonName     string   `json:"legalPersonName"`               // 预填法人姓名
	LegalPersonIdCardNo string   `json:"legalPersonIdCardNo"`           // 预填法人身份证号
	AgentName           string   `json:"agentName"`                     // 预填办理人姓名
	AgentIdCardNo       string   `json:"agentIdCardNo"`                 // 预填办理人身份证
	ImmutableInfoList   []string `json:"immutableInfoList,omitempty"`   // 指定页面不可修改参数
	RedirectUrl         string   `json:"redirectUrl,omitempty"`         // 认证完成后同步重定向跳转H5页面地址
	NotifyUrl           string   `json:"notifyUrl,omitempty"`           // 认证完成后异步通知地址
	AuthMode            int      `json:"authMode"`                      // 是否开启支付宝快捷认证 (1:不开启，2:开启支付宝企业认证)
	ZhimaScheme         string   `json:"zhimaScheme,omitempty"`         // 自有APP或支付宝小程序内集成时，认证结束后的回跳地址
	BizId               string   `json:"bizId,omitempty"`               // 用户自定义业务编号
	FaceAuthMode        int      `json:"faceAuthMode"`                  // 人脸识别方式
	ShowResult          int      `json:"showResult"`                    // 认证结束后是否展示结果页
	MobileRequired      int      `json:"mobileRequired"`                // 签约手机号采集标记 (1:是，0:否)
	IsIframe            int      `json:"isIframe"`                      // 腾讯云H5人脸需要开启无Cookie模式，或使用IFrame框架
	IsNotice            int      `json:"isNotice"`                      // 是否将认证链接以短信形式通知用户 (0:否，1:是)
	NoticeMobile        string   `json:"noticeMobile,omitempty"`        // 通知手机号
	NeedSignPwd         int      `json:"needSignPwd"`                   // 是否采集签约密码参数 (0:否，1:是)
}

type CreateEnterpriseAccountResponse struct {
	Code      int                         `json:"code"`
	Msg       string                      `json:"msg"`
	Data      CreateEnterpriseAccountData `json:"data"`
	RequestId string                      `json:"requestId"`
}

type CreateEnterpriseAccountData struct {
	Result      float64 `json:"result"`   // 认证结果： 0.未认证 1.认证成功 2.认证失败
	SerialNo    string  `json:"serialNo"` //认证流水号
	Type        string  `json:"type"`     //认证类型
	FaceUrl     string  `json:"faceUrl"`  //认证链接
	IdentifyUrl string  `json:"identifyUrl"`
	Process     string  `json:"process"`
}

// 创建企业账号
type AddEnterpriseUserRequest struct {
	Account         string `json:"account"`                   // 用户唯一识别码（证件号、手机号等）
	SerialNo        string `json:"serialNo,omitempty"`        // 实名认证流水号（可选）
	CompanyName     string `json:"companyName,omitempty"`     // 企业名称（可选）
	CreditCode      string `json:"creditCode,omitempty"`      // 企业证件号（可选）
	CreditType      int    `json:"creditType,omitempty"`      // 企业证件类型（默认为1，可选）
	Name            string `json:"name,omitempty"`            // 企业法人姓名（可选）
	IdCard          string `json:"idCard,omitempty"`          // 法人身份证、台胞证、港澳通行证等证件号（可选）
	IdCardType      int    `json:"idCardType,omitempty"`      // 证件类型（默认为1，可选）
	Mobile          string `json:"mobile,omitempty"`          // 签约手机（可选）
	ContactName     string `json:"contactName,omitempty"`     // 联系人姓名（可选）
	ContactIdCard   string `json:"contactIdCard,omitempty"`   // 联系人身份证号（可选）
	SignPwd         string `json:"signPwd,omitempty"`         // 签约密码明文（可选）
	IsSignPwdNotice int    `json:"isSignPwdNotice,omitempty"` // 是否通知签约密码（可选）
	IsNotice        int    `json:"isNotice,omitempty"`        // 是否通知签署（可选）
}

type AddEnterpriseUserResponse struct {
	Code int                   `json:"code"` // 响应码
	Msg  string                `json:"msg"`  // 响应信息
	Data AddEnterpriseUserData `json:"data"` // 响应数据
}

// 响应数据结构体
type AddEnterpriseUserData struct {
	SealNo string `json:"sealNo"` // 印模编号
}

// 查询企业用户
type GetEnterpriseAccountRequest struct {
	Account     string `json:"account,omitempty"`     // 	用户唯一识别码
	CreditCode  string `json:"creditCode,omitempty"`  //	社会统一信用代码
	CompanyName string `json:"companyName,omitempty"` //企业名称
}

type GetEnterpriseAccountResponse struct {
	Code int                                `json:"code"` // 响应码
	Msg  string                             `json:"msg"`  // 响应消息
	Data []GetEnterpriseAccountResponseData `json:"data"` // 数据部分，是一个 Data 类型的切片
}

type GetEnterpriseAccountResponseData struct {
	Account      string `json:"account"`                // 用户账号，用户唯一识别码
	Name         string `json:"name"`                   // 个人用户姓名/企业法人姓名
	CompanyName  string `json:"companyName,omitempty"`  // 企业名称（可为空）
	IdCard       string `json:"idCard"`                 // 个人用户证件号/企业法人身份证号
	UserType     int    `json:"userType"`               // 用户类型：1：企业，2：个人
	Status       int    `json:"status"`                 // 用户状态：0：未认证，1：已认证
	CreditCode   string `json:"creditCode,omitempty"`   // 社会统一信用代码（可为空）
	BankCard     string `json:"bankCard,omitempty"`     // 用户银行卡号（可为空）
	PortVersion  int    `json:"portVersion,omitempty"`  // 用户添加时调用的接口版本：0：历史接口，1：V2版本接口（可为空）
	IdentifyType int    `json:"identifyType,omitempty"` // 认证类型（可为空）
	AuthType     int    `json:"authType,omitempty"`     // 认证方式（可为空）
	CreateTime   string `json:"createTime"`             // 创建时间
	IdentifyTime string `json:"identifyTime,omitempty"` // 认证时间（可为空）
	SerialNo     string `json:"serialNo,omitempty"`     // 实名认证流水号（可为
}

// 个人网页刻章
type PersonalSealInfo struct {
	HwBoardType int    `json:"hwBoardType"` // 手写类型：1.普通手写 2.智能识别 3.宋体印章
	Account     string `json:"account"`     // 用户唯一识别码，hwBoardType=2或3时，account/sealText二选一
	SealText    string `json:"sealText"`    // 印模文本，hwBoardType=2或3时，account/sealText二选一
	IsDefault   int    `json:"isDefault"`   // 是否为默认印章（account非空生效），0 否，1 是
	SealNo      string `json:"sealNo"`      // 印章编号
	RedirectUrl string `json:"redirectUrl"` // 印章制作完成后同步跳转地址
	NotifyUrl   string `json:"notifyUrl"`   // 印章制作完成后异步通知地址
}

type PersonalSealResponseData struct {
	Code int    `json:"code"` // 响应码
	Msg  string `json:"msg"`  // 响应消息
	Data struct {
		BizImgNo   string `json:"bizImgNo"`   // 图片编号
		HwBoardUrl string `json:"hwBoardUrl"` // 手写板URL
	} `json:"data"`
}

// 获取印章信息
type GetSealInfoRequest struct {
	Account string `json:"account"` // 用户唯一识别码
	SealNo  string `json:"sealNo"`  // 印章编号
}

// 定义 seal 信息结构体
type Seal struct {
	SealName  string `json:"sealName"`         // 印章名称
	SealUrl   string `json:"sealUrl"`          // 印章地址
	IsDefault int    `json:"isDefault"`        // 是否为默认印章，0 否，1 是
	SealNo    string `json:"sealNo,omitempty"` // 印章编号（可选）
}

// 定义返回的数据结构
type GetSealInfoResponse struct {
	Code int    `json:"code"` // 响应码
	Msg  string `json:"msg"`  // 响应消息
	Data struct {
		Name        string `json:"name"`        // 姓名
		IdNo        string `json:"idNo"`        // 身份证号
		Mobile      string `json:"mobile"`      // 手机号
		UserType    int    `json:"userType"`    // 用户类型
		CompanyName string `json:"companyName"` // 公司名称
		List        []Seal `json:"list"`        // 印章列表
	} `json:"data"`
}

// 设置默认印章
type SetDefaultSealRequest struct {
	Account string `json:"account"` // 用户唯一识别码
	SealNo  string `json:"sealNo"`  // 印章编号
}

type SetDefaultSealResponse struct {
	Code int         `json:"code"` // 响应码
	Msg  string      `json:"msg"`  // 响应消息
	Data interface{} `json:"data"` // 数据部分，可以是任何类型（此例中为 null）
}

// 删除印章
type RemoveSealRequest struct {
	Account string `json:"account"` // 用户唯一识别码
	SealNo  string `json:"sealNo"`  // 印章编号
}

type RemoveSealResponse struct {
	Code int         `json:"code"` // 响应码
	Msg  string      `json:"msg"`  // 响应消息
	Data interface{} `json:"data"` // 数据部分，可以是任何类型（此例中为 null）
}

// 创建企业印章
type CreateEnterpriseSealRequest struct {
	Account     string `json:"account"`               // 用户唯一识别码
	SealNo      string `json:"sealNo,omitempty"`      // 印章编号，未指定时用于新增操作
	RedirectUrl string `json:"redirectUrl,omitempty"` // 印章制作完成后同步跳转地址
	NotifyUrl   string `json:"notifyUrl,omitempty"`   // 印章制作完成后异步通知地址
}

type CreateEnterpriseSealResponse struct {
	Code int         `json:"code"` // 响应码
	Msg  string      `json:"msg"`  // 响应消息
	Data interface{} `json:"data"` // 数据部分，可以是任何类型（此例中为 null）
}

type FileUploadResponse struct {
	Code int    `json:"code"`          // 业务码，100000表示成功，其他表示异常
	Msg  string `json:"msg,omitempty"` // 业务信息，可能为空
	Data struct {
		FileId      string `json:"fileId"`               // 文件ID
		Filename    string `json:"filename"`             // 文件名称
		Extension   string `json:"extension"`            // 文件后缀类型
		Filesize    int64  `json:"filesize,omitempty"`   // 文件大小
		ContentMd5  string `json:"contentMd5,omitempty"` // 文件ContentMD5
		IsUpload    int    `json:"isUpload"`             // 是否已上传，1 是，0 否
		DownloadUrl string `json:"downloadUrl"`          // 文件下载地址
	} `json:"data,omitempty"` // 业务数据，可能为空
}

// 创建签约合同
type CreateContractRequest struct {
	ContractNo           string            `json:"contractNo"`                     // 合同ID，合同唯一编号
	ContractName         string            `json:"contractName"`                   // 合同名称
	ValidityTime         int               `json:"validityTime,omitempty"`         // 合同签署剩余天数
	ValidityDate         string            `json:"validityDate,omitempty"`         // 合同有效截止日期 (格式：yyyyMMddHHmmss)
	SignOrder            int               `json:"signOrder"`                      // 签约方式: 1-无序签约，2-顺序签约
	FileIds              []string          `json:"fileIds,omitempty"`              // 上传文件的唯一标识（可传多个文件）
	ContractFiles        []File            `json:"contractFiles,omitempty"`        // 合同附件
	Templates            []Template        `json:"templates,omitempty"`            // 合同模板列表
	FillData             map[string]string `json:"fillData,omitempty"`             // 填充的数据 (单行文本、多行文本、日期等)
	ComponentData        []Component       `json:"componentData,omitempty"`        // 组件数据（单选、复选、勾选、图片类型）
	TableDatas           []TableData       `json:"tableDatas,omitempty"`           // 表格填充数据
	ReadSeconds          int               `json:"readSeconds,omitempty"`          // 强制阅读时间（秒）
	ReadType             int               `json:"readType,omitempty"`             // 强制阅读设置
	NeedAgree            int               `json:"needAgree,omitempty"`            // 同意协议开关：1-开启，0-关闭
	AutoExpand           int               `json:"autoExpand,omitempty"`           // 多文件时，是否自动展开文件列表
	NotifyUrl            string            `json:"notifyUrl,omitempty"`            // 签署完成后回调通知地址
	CallbackUrl          string            `json:"callbackUrl,omitempty"`          // 过期、拒签或失败状态的回调通知地址
	UserNotifyUrl        string            `json:"userNotifyUrl,omitempty"`        // 用户签署完成后回调通知地址
	RedirectUrl          string            `json:"redirectUrl,omitempty"`          // 合同签署完成后同步回调地址
	RefuseOn             int               `json:"refuseOn,omitempty"`             // 退回按钮开关
	AutoContinue         int               `json:"autoContinue,omitempty"`         // 自动跳转至下一签署人
	ViewFlg              int               `json:"viewFlg,omitempty"`              // 是否允许查看合同内容
	RedirectReturnUrl    string            `json:"redirectReturnUrl,omitempty"`    // 合同发起页面返回按钮跳转url
	RedirectCompletedUrl string            `json:"redirectCompletedUrl,omitempty"` // 合同发起页面完成后跳转url
}

// File 代表文件信息
type File struct {
	FileId   string `json:"fileId"`   // 文件唯一标识
	FileName string `json:"fileName"` // 文件名称
}

// Template 代表合同模板信息
type Template struct {
	TemplateNo string            `json:"templateNo"`         // 合同模板编号
	FileName   string            `json:"fileName"`           // 文件名称
	ContractNo string            `json:"contractNo"`         // 合同编号（用于追加签章的场景）
	FillData   map[string]string `json:"fillData,omitempty"` // 填充数据
}

// Component 代表组件信息
type Component struct {
	Type         int      `json:"type"`                   // 组件类型
	Keyword      string   `json:"keyword"`                // 参数名称
	DefaultValue string   `json:"defaultValue,omitempty"` // 默认值
	Options      []Option `json:"options,omitempty"`      // 选项内容
}

// Option 代表组件选项
type Option struct {
	Index    int  `json:"index"`    // 下标
	Selected bool `json:"selected"` // 是否选中
}

// TableData 代表表格数据
type TableData struct {
	Keyword   string     `json:"keyword"`             // 表格名称
	RowValues []RowValue `json:"rowValues,omitempty"` // 表格填充值
	InsertRow bool       `json:"insertRow,omitempty"` // 是否新增行
	ColValues []string   `json:"colValues,omitempty"` // 动态表格行填充内容
}

// RowValue 代表表格中的行数据
type RowValue struct {
	Value string `json:"value"` // 单元格值
}

type CreateContractResponse struct {
	Code int                        `json:"code"`           // 响应码，100000表示成功，其他表示异常
	Msg  string                     `json:"msg"`            // 响应信息
	Data CreateContractResponseData `json:"data,omitempty"` // 响应数据
}

// ResponseData 代表具体的响应数据内容
type CreateContractResponseData struct {
	PreviewUrl    string         `json:"previewUrl"`              // 合同预览链接（3小时内有效）
	ContractFiles []ContractFile `json:"contractFiles,omitempty"` // 合同文件信息
}

// ContractFile 代表合同文件信息
type ContractFile struct {
	FileName string `json:"fileName"` // 文件名称
	AttachNo int    `json:"attachNo"` // 附件编号
	Page     int    `json:"page"`     // 页数
}

// 发起签约合同
//
//	type SignContractRequest struct {
//		ContractFiles  []MultipartFile `json:"contractFiles,omitempty"`  // 合同附件，支持多文件上传
//		TemplateNos    []string        `json:"templateNos,omitempty"`    // 模板编号，支持多个模板上传
//		ContractConfig ContractConfig  `json:"contractConfig"`           // 合同配置信息
//		PageConfig     PageConfig      `json:"pageConfig,omitempty"`     // 页面配置信息
//		SignConfig     []SignConfig    `json:"signConfig,omitempty"`     // 签署配置
//		NotifyConfig   NotifyConfig    `json:"notifyConfig,omitempty"`   // 回调通知配置
//		RedirectConfig RedirectConfig  `json:"redirectConfig,omitempty"` // 同步跳转配置
//		Signers        []Signer        `json:"signers,omitempty"`        // 合同预添加用户
//		AuthConfig     AuthConfig      `json:"authConfig,omitempty"`     // 陌生人认证配置
//	}
//
//	type MultipartFile struct {
//		// 假设 MultipartFile 结构体定义如下
//		FileName string `json:"fileName"`
//		FileUrl  string `json:"fileUrl"`
//	}
//
//	type ContractConfig struct {
//		ContractNo   string `json:"contractNo"`             // 合同ID，合同唯一编号
//		ContractName string `json:"contractName,omitempty"` // 合同名称
//		ValidityDate string `json:"validityDate,omitempty"` // 合同截止日期
//		SignOrder    int    `json:"signOrder,omitempty"`    // 签约方式：1 无序签约，2 顺序签约
//	}
//
//	type PageConfig struct {
//		ReadSeconds  int `json:"readSeconds,omitempty"`  // 强制阅读时间（秒）
//		ReadType     int `json:"readType,omitempty"`     // 强制阅读设置
//		NeedAgree    int `json:"needAgree,omitempty"`    // 同意协议开关
//		AutoExpand   int `json:"autoExpand,omitempty"`   // 是否自动展开文件列表
//		RefuseOn     int `json:"refuseOn,omitempty"`     // 退回按钮开关
//		AutoContinue int `json:"autoContinue,omitempty"` // 自动跳转至下一签署人
//		ViewFlg      int `json:"viewFlg,omitempty"`      // 是否允许查看合同内容
//	}
//
//	type SignConfig struct {
//		InitializedNotice int `json:"initializedNotice,omitempty"` // 是否接收合同签署链接的短信通知
//		CompletedNotice   int `json:"completedNotice,omitempty"`   // 是否通知合同签署完成
//		FaceAuthMode      int `json:"faceAuthMode,omitempty"`      // 人脸识别方式
//		AutoSwitch        int `json:"autoSwitch,omitempty"`        // 自动切换签约方式
//		DateWatermark     int `json:"dateWatermark,omitempty"`     // 是否添加日期水印
//		AutoSms           int `json:"autoSms,omitempty"`           // 是否自动触发验证码短信
//	}
//
//	type NotifyConfig struct {
//		CompletedUrl  string `json:"completedUrl,omitempty"`  // 合同签署完成回调地址
//		FailedUrl     string `json:"failedUrl,omitempty"`     // 失败状态回调地址
//		UserSignedUrl string `json:"userSignedUrl,omitempty"` // 用户签署完成回调地址
//	}
//
//	type RedirectConfig struct {
//		SignedUrl      string `json:"signedUrl,omitempty"`      // 合同签署完成后同步回调地址
//		InitializedUrl string `json:"initializedUrl,omitempty"` // 合同发起页面完成后跳转URL
//	}
//
//	type Signer struct {
//		Account      string `json:"account"`                // 签约用户账号
//		SignKey      string `json:"signKey,omitempty"`      // 签署区名称
//		ValidateType int    `json:"validateType,omitempty"` // 签署方式
//		NoticeMobile string `json:"noticeMobile,omitempty"` // 通知手机号
//		IsFixed      int    `json:"isFixed,omitempty"`      // 是否固定签约用户
//	}
//type AuthConfig struct {
//	AuthTypeList        []int    `json:"authTypeList"`                  // 选择显示给个人/办理人的认证方式
//	CompanyAuthTypeList []int    `json:"companyAuthTypeList,omitempty"` // 公司认证方式
//	ImmutableInfoList   []string `json:"immutableInfoList,omitempty"`   // 不可修改参数
//	ShowAuthPage        int      `json:"showAuthPage,omitempty"`        // 是否展示授权页
//	FaceAuthMode        int      `json:"faceAuthMode,omitempty"`        // 人脸识别方式
//	NeedSignPwd         int      `json:"needSignPwd,omitempty"`         // 是否采集签约密码
//}

//
//type SignContractResponse struct {
//	Code int           `json:"code"`
//	Msg  string        `json:"msg"`
//	Data *ContractData `json:"data,omitempty"`
//}
//
//type ContractData struct {
//	ContractNo  string `json:"contractNo"`
//	InitiateUrl string `json:"initiateUrl"`
//}

// 查询合同签署状态
type GetContractRequest struct {
	ContractNo string `json:"contractNo"` // 合同唯一编号
}

type GetContractResponse struct {
	Code int                     `json:"code"`           // 响应码，100000表示成功，其他表示异常
	Msg  string                  `json:"msg"`            // 响应信息
	Data GetContractContractData `json:"data,omitempty"` // 响应数据
}

// ContractData 代表合同数据
type GetContractContractData struct {
	ContractNo      string         `json:"contractNo"`                // 合同唯一编号
	Status          int            `json:"status"`                    // 合同状态
	ContractName    string         `json:"contractName"`              // 合同名称
	ValidityTime    string         `json:"validityTime"`              // 合同有效期
	PreviewUrl      string         `json:"previewUrl"`                // 合同预览链接
	EmbeddedUrl     string         `json:"embeddedUrl"`               // 合同嵌入式拖章链接
	Remark          string         `json:"remark,omitempty"`          // 退回/拒签原因
	SignUser        []SignUser     `json:"signUser"`                  // 合同用户信息
	ContractViewHis []ContractView `json:"contractViewHis,omitempty"` // 访问日志
}

// SignUser 代表合同用户信息
type SignUser struct {
	Account          string `json:"account"`                    // 用户唯一识别码
	SignUrl          string `json:"signUrl,omitempty"`          // 合同签署链接
	PwdSignUrl       string `json:"pwdSignUrl,omitempty"`       // 密码签署链接
	SignOrder        int    `json:"signOrder"`                  // 顺序签约序号（无序签约默认都是1）
	Name             string `json:"name,omitempty"`             // 用户姓名
	IdCard           string `json:"idCard,omitempty"`           // 用户身份证
	Mobile           string `json:"mobile"`                     // 手机号（签约短信通知手机号）
	CompanyName      string `json:"companyName,omitempty"`      // 企业名称
	UserType         int    `json:"userType"`                   // 用户类型：1：企业 2：个人
	SealNo           string `json:"sealNo,omitempty"`           // 印章编号
	SignType         int    `json:"signType"`                   // 签约类型：1：代签 2：无感知签 3：有感知签
	ValidateType     int    `json:"validateType"`               // 签约校验方式：1：验证码 2：签约密码 3：人脸识别 4：手写
	SignStatus       int    `json:"signStatus"`                 // 签约状态：1：签约中 2：已签约 3：待签约 4：拒签
	SignFinishedTime string `json:"signFinishedTime,omitempty"` // 签约完成时间
	SignMark         string `json:"signMark,omitempty"`         // 业务系统传递的唯一标识（自定义业务编号）
}

// ContractView 代表合同访问日志
type ContractView struct {
	AccessTime string `json:"accessTime"` // 访问时间
	Detail     string `json:"detail"`     // 访问详情
	Opened     int    `json:"opened"`     // 是否签署
}

// 添加签署方
type AddSignerRequest struct {
	ContractNo               string                  `json:"contractNo"`                          // 合同唯一编码
	Account                  string                  `json:"account"`                             // 用户唯一识别码
	SignType                 int                     `json:"signType"`                            // 签约方式
	SealNo                   string                  `json:"sealNo,omitempty"`                    // 印章编号
	AuthSignAccount          string                  `json:"authSignAccount,omitempty"`           // 授权签约用户
	NoticeMobile             string                  `json:"noticeMobile,omitempty"`              // 通知手机号
	SignOrder                string                  `json:"signOrder,omitempty"`                 // 签约顺序编号
	IsNotice                 int                     `json:"isNotice,omitempty"`                  // 是否接收签署通知
	ValidateType             int                     `json:"validateType,omitempty"`              // 签署方式
	FaceAuthMode             int                     `json:"faceAuthMode,omitempty"`              // 人脸识别方式
	ValidateTypeList         string                  `json:"validateTypeList,omitempty"`          // 组合签署方式
	AutoSwitch               int                     `json:"autoSwitch,omitempty"`                // 自动切换签约方式
	IsNoticeComplete         int                     `json:"isNoticeComplete,omitempty"`          // 合同完成后是否通知
	WaterMark                int                     `json:"waterMark,omitempty"`                 // 是否添加日期水印
	AutoSms                  int                     `json:"autoSms,omitempty"`                   // 是否自动触发验证码短信
	CustomSignFlag           int                     `json:"customSignFlag,omitempty"`            // 签章位置策略
	SignStrategyList         []AddSignerSignStrategy `json:"signStrategyList,omitempty"`          // 签章策略
	SignStrikeList           []SignStrike            `json:"signStrikeList,omitempty"`            // 骑缝章策略
	ReceiverFillStrategyList []ReceiverFillStrategy  `json:"receiverFillStrategyList ,omitempty"` // 接收方模板填充策略
	AuthConfig               AuthConfig              `json:"authConfig,omitempty"`                // 陌生签署人认证参数配置
}

type AddSignerSignStrategy struct {
	AttachNo     int     `json:"attachNo"`           // 附件编号
	LocationMode int     `json:"locationMode"`       // 定位方式
	SealNo       string  `json:"sealNo,omitempty"`   // 印章编号
	CanDrag      int     `json:"canDrag,omitempty"`  // 是否可以拖动
	SignKey      string  `json:"signKey,omitempty"`  // 签署区名称key
	SignType     int     `json:"signType,omitempty"` // 印章类型
	SignPage     int     `json:"signPage,omitempty"` // 签章页码
	SignX        float64 `json:"signX,omitempty"`    // 签章X位置比例
	SignY        float64 `json:"signY,omitempty"`    // 签章Y位置比例
	OffsetX      float64 `json:"offsetX,omitempty"`  // 坐标偏移量X
	OffsetY      float64 `json:"offsetY,omitempty"`  // 坐标偏移量Y
}

type SignStrike struct {
	AttachNo   int     `json:"attachNo"`          // 附件编号
	CrossStyle int     `json:"crossStyle"`        // 骑缝类型
	SignPage   string  `json:"signPage"`          // 签约页码范围
	OddEven    int     `json:"oddEven,omitempty"` // 奇偶页标志
	OffsetX    float64 `json:"offsetX,omitempty"` // 偏移量X
	OffsetY    float64 `json:"offsetY,omitempty"` // 偏移量Y
}

type ReceiverFillStrategy struct {
	AttachNo  int           `json:"attachNo"`            // 附件编号
	Key       string        `json:"key"`                 // 参数名称
	Value     string        `json:"value,omitempty"`     // 填充值
	FillStage int           `json:"fillStage,omitempty"` // 填充阶段
	Options   []OptionsList `json:"options,omitempty"`   //	单、复选选项内容
	RowValues []RowValues   `json:"rowValues,omitempty"` //表格填充值
}

type OptionsList struct {
	Index    int  `json:"index"`
	Selected bool `json:"selected"`
}

type RowValues struct {
	InsertRow bool          `json:"insertRow"`
	ColValues []OptionsList `json:"colValues"`
}

type AuthConfig struct {
	AuthTypeList        []int  `json:"authTypeList,omitempty"`        // 个人认证方式
	CompanyAuthTypeList []int  `json:"companyAuthTypeList,omitempty"` // 公司认证方式
	ShowAuthPage        int    `json:"showAuthPage,omitempty"`        // 是否展示授权页
	FaceAuthMode        int    `json:"faceAuthMode,omitempty"`        // 人脸识别方式
	NeedSignPwd         int    `json:"needSignPwd,omitempty"`         // 是否采集签约密码
	IsIframe            int    `json:"isIframe,omitempty"`            // 是否使用iframe
	WillType            string `json:"willType,omitempty"`            // 视频双录模式
	SignMark            string `json:"signMark,omitempty"`            // 业务系统传递的唯一标识
}

// 添加签署方响应
type AddSignerResponse struct {
	Code int    `json:"code"`           // 响应码，100000表示成功，其他表示异常
	Msg  string `json:"msg"`            // 响应信息
	Data *Data  `json:"data,omitempty"` // 响应数据
}

// Data struct represents the data object in the response
type Data struct {
	ContractNo   string              `json:"contractNo"`   // 合同编号
	ContractName string              `json:"contractName"` // 合同名称
	ValidityTime string              `json:"validityTime"` // 合同有效期
	PreviewUrl   string              `json:"previewUrl"`   // 合同预览链接
	SignUsers    []AddSignerSignUser `json:"signUser"`     // 合同用户信息
}

// SignUser struct represents each user that is signing the contract
type AddSignerSignUser struct {
	Account    string `json:"account"`             // 用户唯一识别码
	SignUrl    string `json:"signUrl"`             // 合同签署链接
	PwdSignUrl string `json:"pwdSignUrl"`          // 密码签署链接
	SignOrder  int    `json:"signOrder,omitempty"` // 顺序签约的序号
	Name       string `json:"name"`                // 用户姓名
	IDCard     string `json:"idCard"`              // 用户身份证
	SignMark   string `json:"signMark,omitempty"`  // 业务系统传递的唯一标识（自定义业务编号）
}

// 合同预览
type PreviewContractRequest struct {
	ContractNo       string                            `json:"contractNo"`        // 合同唯一编号
	Account          string                            `json:"account"`           // 用户唯一识别码
	IsWrite          int                               `json:"isWrite,omitempty"` // 是否手写章（个人用户必传），1：是，0：否
	SignStrategyList []PreviewContractSignStrategyList `json:"signStrategyList"`  // 签署策略列表
}

type PreviewContractSignStrategyList struct {
	AttachNo     int     `json:"attachNo"`          // 文件名
	LocationMode int     `json:"locationMode"`      // 定位方式：2：坐标签章，3：关键字签章，4：模板坐标签章
	SignKey      string  `json:"signKey,omitempty"` // 关键字/签署方（定位方式为关键字签章与模板坐标签章时必传）
	SignPage     int     `json:"signPage"`          // 签约页码
	CanDrag      int     `json:"canDrag"`           //签章位置是否可以拖动 1：可以， 其他值：不可以
	SignX        float64 `json:"signX,omitempty"`   // 签章位置与当前签约文件的左内边距与当前签约文件宽度的比例（精确到小数点后2位）（定位方式为坐标签章时必传）
	SignY        float64 `json:"signY,omitempty"`   // 签章位置与当前签约文件的上内边距与当前签约文件高度的比例（精确到小数点后2位）（定位方式为坐标签章时必传）
}

type PreviewContractResponse struct {
	Code int    `json:"code"`           // 响应码，100000表示成功，其他表示异常
	Msg  string `json:"msg"`            // 响应信息
	Data string `json:"data,omitempty"` // 预览链接，非必选
}

// 撤销合同
type ContractWithdrawRequest struct {
	ContractNo       string `json:"contractNo"`                 // 合同唯一编码
	WithdrawReason   string `json:"withdrawReason,omitempty"`   // 撤销原因，最多50字（可选）
	IsNoticeSignUser bool   `json:"isNoticeSignUser,omitempty"` // 是否短信通知签署用户（可选）
}

type ContractWithdrawResponse struct {
	Code int    `json:"code"`           // 响应码，100000表示成功，其他表示异常
	Msg  string `json:"msg"`            // 响应信息
	Data string `json:"data,omitempty"` // 预览链接，非必选
}

// 查询模板列表
type TemplateListRequest struct {
	Page          int    `json:"page,omitempty"`          // 页数（不传默认1）
	Rows          int    `json:"rows,omitempty"`          // 每页数据量（不传默认10）
	TemplateIdent string `json:"templateIdent,omitempty"` // 模板编号
}

type TemplateListResponse struct {
	Code int           `json:"code"`           // 响应码：100000 表示成功，其它表示异常
	Msg  string        `json:"msg"`            // 响应信息，注意：请根据 code 来判断错误情况，不应该依赖 msg 匹配
	Data *TemplateData `json:"data,omitempty"` // 模板列表信息，非必传
}

// TemplateData 表示模板列表详情
type TemplateData struct {
	Total    int64          `json:"total"`           // 总模板数量
	PageNum  int            `json:"pageNum"`         // 页码
	PageSize int            `json:"pageSize"`        // 每页数据量
	Size     int            `json:"size"`            // 当页数据量
	Pages    int            `json:"pages,omitempty"` // 总页数，非必传
	List     []TemplateInfo `json:"list"`            // 模板列表
}

// TemplateInfo 表示单个模板信息
type TemplateInfo struct {
	TemplateIdent string `json:"templateIdent"`     // 模板编号
	TemplateName  string `json:"templateName"`      // 模板名称
	TemplateType  int    `json:"templateType"`      // 模板类型：1：word，2：pdf，3：html
	Page          int    `json:"page"`              // 模板页数
	Sponsor       bool   `json:"sponsor"`           // 是否含发起方填写
	ReceiverFill  bool   `json:"receiverFill"`      // 是否含接收方填写
	Param         bool   `json:"param"`             // 是否含填充参数
	Sign          bool   `json:"sign"`              // 是否含签约参数
	Status        int    `json:"status"`            // 模板状态：0：删除，1：使用中，2：停用
	Url           string `json:"url,omitempty"`     // 模板预览地址（有效时间30分钟），非必传
	SyncUrl       string `json:"syncUrl,omitempty"` // 同步模板预览地址（有效时间30分钟），非必传
	SyncStatus    int    `json:"syncStatus"`        // 模板同步状态：0：未同步，1：已同步，2：同步过时【注意：此字段逻辑不针对老数据，当旧的模板再次同步后进入此逻辑】
	CreateTime    string `json:"createTime"`        // 创建时间
	ModifyTime    string `json:"modifyTime"`        // 更新时间
}

// downloadContract下载合同模板
type ContractDownloadRequest struct {
	ContractNo       string `json:"contractNo"`                 // 合同唯一编码
	Outfile          string `json:"outfile,omitempty"`          // 文件本地路径（下载的文件，写到本地）
	Force            int    `json:"force,omitempty"`            // 强制下载标识
	DownloadFileType int    `json:"downloadFileType,omitempty"` // 下载文件类型
}

type DownloadContractResponse struct {
	Code int       `json:"code"`           // 响应码
	Msg  string    `json:"msg"`            // 响应信息
	Data *FileData `json:"data,omitempty"` // 响应数据，可能为null
}

// 文件数据结构体
type FileData struct {
	FileName string `json:"fileName"` // 文件名
	Md5      string `json:"md5"`      // 文件md5值
	FileType int    `json:"fileType"` // 文件类型：0: PDF, 1: ZIP
	Size     int    `json:"size"`     // 文件大小
	Data     string `json:"data"`     // Base64字符串
}

// 企业法人运营商三要素认证
type AuthCompanyMobile3Request struct {
	CompanyName string `json:"companyName"` // 企业名称
	CreditCode  string `json:"creditCode"`  // 社会统一信用代码
	RealName    string `json:"realName"`    // 法人姓名
	IdCardNo    string `json:"idCardNo"`    // 法人身份证号
	Mobile      string `json:"mobile"`      // 法人手机号（限中国大陆11位手机号）
}

type AuthCompanyMobile3Response struct {
	Code int      `json:"code"`           // 响应码，100000表示成功，其他表示异常
	Msg  string   `json:"msg"`            // 响应信息
	Data AuthData `json:"data,omitempty"` // 数据，包含认证相关信息
}

type AuthData struct {
	Result   int    `json:"result"`   // 认证结果：0 - 暂无结果/认证中，1 - 成功，2 - 失败
	SerialNo string `json:"serialNo"` // 认证流水号
	Type     string `json:"type"`     // 认证类型
}

// 认证验证码回填校验，通过后即完成实名认证。
type AuthCaptchaVerifyRequest struct {
	SerialNo string `json:"serialNo"` // 认证流水号
	Captcha  string `json:"captcha"`  // 短信验证码
}

type AuthCaptchaVerifyResponse struct {
	Code int      `json:"code"`           // 响应码，100000表示成功，其他表示异常
	Msg  string   `json:"msg"`            // 响应信息
	Data AuthData `json:"data,omitempty"` // 数据，包含认证相关信息，omitempty表示如果为空则不序列化
}

// 个人运营商三要素认证请求
type AuthPersonMobile3Request struct {
	RealName string `json:"realName"` // 真实姓名
	IdCardNo string `json:"idCardNo"` // 身份证号
	Mobile   string `json:"mobile"`   // 手机号码（限中国大陆11位手机号）
}
type AuthPersonMobile3Response struct {
	Code int      `json:"code"`           // 响应码，100000表示成功，其他表示异常
	Msg  string   `json:"msg"`            // 响应信息
	Data AuthData `json:"data,omitempty"` // 数据，包含认证相关信息
}

// 发起用户批量签署
type BatchSignByAccountRequest struct {
	Account          string     `json:"account"`                    // 合同签署用户标识或合同授权签署用户标识（必填）
	Mobile           string     `json:"mobile,omitempty"`           // 签约短信通知手机号
	IsNotice         int        `json:"isNotice,omitempty"`         // 是否接收短信通知：0-否，1-是
	ContractNos      []string   `json:"contractNos,omitempty"`      // 指定批量签署的合同编号，最多15条
	ForcedRead       int        `json:"forcedRead,omitempty"`       // 是否强制阅读合同：1-是，2-否（默认）
	ValidateType     int        `json:"validateType,omitempty"`     // 单一签署方式（如仅短信验证），若和 ValidateTypeList 均有值，优先以 ValidateTypeList 为准
	ValidateTypeList []int      `json:"validateTypeList,omitempty"` // 组合签署方式，如：1,2,3，优先级高于 ValidateType
	FaceAuthMode     int        `json:"faceAuthMode,omitempty"`     // 人脸识别方式（外层通用设置）：1-支付宝，2-H5（默认），4-微信小程序，5-支付宝H5
	RedirectUrl      string     `json:"redirectUrl,omitempty"`      // 批量签署完成后前端跳转地址
	AuthConfig       AuthConfig `json:"authConfig,omitempty"`       // 陌生人认证配置
}

// 发起用户批量签署 的响应结构
type BatchSignByAccountResponse struct {
	Code int    `json:"code"`           // 响应码，100000 表示成功，其他为错误
	Msg  string `json:"msg"`            // 响应信息，提示信息，仅用于展示
	Data string `json:"data,omitempty"` // 批量签署短链接，有效期2小时，仅成功时返回
}
