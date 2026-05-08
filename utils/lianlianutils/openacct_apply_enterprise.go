package lianlianutils

import (
	"encoding/json"
	"fmt"
)

// 企业开户风险控制结构体
type EnterpriseRiskItem struct {
	// 根据企业开户风险控制要求填充具体字段，此处仅占位
}

// 企业开户基本信息结构体
type EnterpriseBasicInfo struct {
	RegPhone         string `json:"reg_phone"`                    //绑定手机号
	RegPhoneEvidence string `json:"reg_phone_evidence,omitempty"` //绑定手机证明文件。
	UserName         string `json:"user_name"`                    //用户名称
	IdType           string `json:"id_type"`                      //证件类型
	IdNo             string `json:"id_no"`                        //证件号码
	IdExp            string `json:"id_exp"`                       //证件有效期
	IdStd            string `json:"id_std,omitempty"`             //证件签发日
	UnifiedCode      string `json:"unified_code"`                 //统一社会信用代码证
	Address          string `json:"address"`                      //企业地址
	AddressPic       string `json:"address_pic,omitempty"`        //经营地址照片
	RegEmail         string `json:"reg_email"`                    //注册邮箱
	Password         string `json:"password,omitempty"`           //密码
	RandomKey        string `json:"random_key,omitempty"`         //密码随机因子key
}

// 企业开户绑卡信息结构体
type EnterpriseLinkedAcctInfo struct {
	LinkedAccttype   string `json:"linked_accttype,omitempty"`   //绑定账户类型
	LinkedAcctno     string `json:"linked_acctno"`               //绑定银行账号
	LinkedBankcode   string `json:"linked_bankcode,omitempty"`   //银行编码 绑定账户类型为企业对公户必传
	LinkedBrbankname string `json:"linked_brbankname,omitempty"` //对公账户开户行名
	LinkedBrbankno   string `json:"linked_brbankno,omitempty"`   //对公账户开户行号 绑定账户类型为企业对公户必传
	LinkedAcctname   string `json:"linked_acctname,omitempty"`   //对公账户名 绑定账户类型为企业对公户必传
	LinkedPhone      string `json:"linked_phone,omitempty"`      //银行预留手机号 绑定账户类型为企业对公户必传
}

// 企业法定代表人信息结构体
type EnterpriseLegalreptInfo struct {
	LegalreptName   string `json:"legalrept_name"`              //法定代表人姓名
	LegalreptPhone  string `json:"legalrept_phone"`             //法定代表人手机号
	LegalreptIdType string `json:"legalrept_id_type,omitempty"` //法人代表证件类型
	LegalreptIdno   string `json:"legalrept_idno"`              //法定代表人身份证号
	IdEmblem        string `json:"id_emblem"`                   //企业用户法人身份证国徽面原件或加盖公章复印件照片
	IdPortrait      string `json:"id_portrait"`                 //企业用户法人身份证人像面原件或加盖公章复印件照片
	LegalreptIexp   string `json:"legalrept_idexp"`             //法定代表人身份证到期日
	LegalreptStd    string `json:"legalrept_std,omitempty"`     //法定代表人证件签发日
}

// 企业联系人信息结构体
type EnterpriseContactsInfo struct {
	ContactsName   string `json:"contacts_name"`              //联系人姓名
	ContactsPhone  string `json:"contacts_phone"`             //联系人手机号
	ContactsIdType string `json:"contacts_id_type,omitempty"` //联系人证件类型
	ContactsIdno   string `json:"contacts_idno,omitempty"`    //联系人证件号
}

// 企业经营信息结构体
type EnterpriseBusinessInfo struct {
	Scale             string `json:"scale,omitempty"`              //企业规模
	IndustryCode      string `json:"industry_code,omitempty"`      //行业代码
	RegisteredCapital string `json:"registered_capital,omitempty"` //注册资本，单位：万元
	BusinessScope     string `json:"business_scope,omitempty"`     //经营范围
	OpenPermit        string `json:"open_permit,omitempty"`        //开户许可证
}

// 企业基本户信息结构体
type EnterpriseBasicAcctInfo struct {
	BasicacctBankcode string `json:"basicacct_bankcode"` //企业基本户银行编码
	BasicacctNo       string `json:"basicacct_no"`       //企业基本户帐号
}

// 企业受益所有人信息结构体（可选）
type EnterpriseUboInfos struct {
	UboName     string `json:"ubo_name"`               //受益人名称
	UboNameEn   string `json:"ubo_name_en"`            //受益人名称拼音
	UboPhone    string `json:"ubo_phone,omitempty"`    //受益人手机号
	IdType      string `json:"id_type"`                //证件类型
	IdNo        string `json:"id_no"`                  //证件号码
	IdEmblem    string `json:"id_emblem"`              //身份证国徽面原件照片
	IdPortrait  string `json:"id_portrait"`            //身份证人像面原件照片
	IdExp       string `json:"id_exp"`                 //证件有效期
	IdIssue     string `json:"id_issue,omitempty"`     //证件签发日期
	Address     string `json:"address"`                //受益人地址
	UboEvidence string `json:"ubo_evidence,omitempty"` //证明文件
	UboType     string `json:"ubo_type"`               //受益所有人类型
}

// 企业开户账户申请信息结构体
type EnterpriseAccountInfo struct {
	AccountType string `json:"account_type"`
}

// 企业用户开户申请请求结构体
type OpenAcctApplyEnterpriseRequest struct {
	Timestamp          string                   `json:"timestamp"`
	OidPartner         string                   `json:"oid_partner"`
	UserId             string                   `json:"user_id"`
	TxnSeqno           string                   `json:"txn_seqno"`
	TxnTime            string                   `json:"txn_time"`
	NotifyUrl          string                   `json:"notify_url"`
	RiskItem           *EnterpriseRiskItem      `json:"risk_item,omitempty"`
	AgreeOpenAgreement string                   `json:"agree_open_agreement,omitempty"`
	BasicInfo          EnterpriseBasicInfo      `json:"basicInfo"`
	LinkedAcctInfo     EnterpriseLinkedAcctInfo `json:"linkedAcctInfo,omitempty"`
	LegalreptInfo      EnterpriseLegalreptInfo  `json:"legalreptInfo"`
	ContactsInfo       EnterpriseContactsInfo   `json:"contactsInfo"`
	BusinessInfo       EnterpriseBusinessInfo   `json:"businessInfo,omitempty"`
	BasicAcctInfo      EnterpriseBasicAcctInfo  `json:"basicAcctInfo"`
	UboInfos           []EnterpriseUboInfos     `json:"uboInfos,omitempty"`
	AccountInfo        *EnterpriseAccountInfo   `json:"accountInfo,omitempty"`
}

type RedEnterpriseBankResponse struct {
	RetCode    string `json:"ret_code"`    // 请求结果代码，长度4，必返回。0000表示交易成功。
	RetMsg     string `json:"ret_msg"`     // 请求结果描述，长度32，必返回。
	OidPartner string `json:"oid_partner"` // 商户号，长度18，必返回。系统分配给平台商户的唯一编号。
	UserId     string `json:"user_id"`     // 商户用户唯一编号，长度64，必返回。用户在商户系统中的唯一编号。
	UserName   string `json:"user_name"`   // 用户名称，长度85，必返回。
	TxnSeqno   string `json:"txn_seqno"`   // 商户系统唯一交易流水号，长度64，必返回。
	AccpTxno   string `json:"accp_txno"`   // ACCP系统交易单号，长度20，请求受理成功时返回。
	OidUserno  string `json:"oid_userno"`  // ACCP系统用户编号，长度32，请求受理成功时返回。用户注册成功后ACCP系统返回的用户编号。
	Token      string `json:"token"`       // 授权令牌，长度32，可能返回。绑定账户类型是法人银行卡时验证使用，有效期30分钟。
	UserStatus string `json:"user_status"` // 用户状态，长度32，可能返回。可能的值包括：
	// ACTIVATE_PENDING: 已登记或开户失败（原待激活）
	// CHECK_PENDING: 审核中（原待审核）
	// REMITTANCE_VALID_PENDING: 审核通过，待打款验证（企业用户使用，暂未要求）
	// NORMAL: 正常
	// CANCEL: 销户
	// PAUSE: 暂停
	// ACTIVATE_PENDING_NEW: 待激活
}

// OpenAccountApplyEnterprise 函数用于提交企业账户开通申请
//
// 参数：
//
//	env string: 环境标识，如"prod"或"test"
//	data OpenAcctApplyEnterpriseRequest: 开通账户申请请求体
//
// 返回值：
//
//	*RedEnterpriseBankResponse: 企业账户开通响应结果指针
//	error: 错误信息，如果请求成功则为nil
//
// 说明：
//
//	该函数首先通过GetApiUrl函数获取API请求的URL，然后通过json.Marshal函数将请求体序列化为JSON格式。
//	接着，通过GetHeaders函数获取请求头信息，并通过SendPOSTRequest函数发送POST请求。
//	如果请求失败，则返回错误信息。
//	如果请求成功，则通过json.Unmarshal函数将响应数据反序列化为RedEnterpriseBankResponse结构体，并打印响应内容。
//	最后，返回反序列化后的响应数据指针和错误信息。
//
// 文档：https://open.lianlianpay.com/docs/accp/accpstandard/openacct-apply-enterprise.html
func OpenAccountApplyEnterprise(env string, data OpenAcctApplyEnterpriseRequest) (*RedEnterpriseBankResponse, error) {
	url := GetApiUrl(env, "v1/acctmgr/openacct-apply-enterprise")
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return nil, fmt.Errorf("开户申请失败")
	}
	var red RedEnterpriseBankResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	// 输出响应内容
	fmt.Println("企业开户验证响应数据: ", string(responseData))
	return &red, nil
}
