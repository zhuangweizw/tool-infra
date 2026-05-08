package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type NormalIndividualApplyRequest struct {
	// 开户账户申请信息, 当合作银行为连连ACS时，需要上传需求账户属性和等级，系统会尽可能满足等级需求。
	AccountInfo OpenAccountInfo `json:"account_info"`
	// 是否同意开户协议, 是否同意开户协议。 同意：Y 不同意：N
	AgreeOpenAgreement AgreeOpenAgreement `json:"agree_open_agreement,omitempty"`
	// 开户基本信息, 开户基本信息
	BasicInfo AccountBasicInfo `json:"basic_info"`
	// 开户绑卡信息, 开户绑卡信息
	// 若合作银行非ACS，则linkedAcctInfo字段必传。
	// 若上传该字段，在个人开户验证时会校验银行预留手机号下发的短信。
	LinkedAcctInfo NormalLinkedAcctInfo `json:"linked_acct_info"`
	// 商户编号, 商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 异步通知地址, 交易结果异步通知接收地址，建议HTTPS协议
	NotifyURL string `json:"notify_url"`
	// 风险控制参数, 风险控制参数。连连风控部门要求商户统一传入风险控制参数字段，字段值为json 字符串的形式。传入示例及要求见风险控制说明。
	RiskItem *string `json:"risk_item,omitempty"`
	// 子商户编号, 服务商模式使用
	SubMchid *string `json:"sub_mchid,omitempty"`
	// 交易流水号, 商户系统唯一交易流水号
	TxnSeqno string `json:"txn_seqno"`
	// 商户系统交易时间, 商户系统交易时间。 格式：yyyyMMddHHmmss。
	TxnTime string `json:"txn_time"`
	// 商户用户唯一编号, 用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
}

// 开户账户申请信息, 当合作银行为连连ACS时，需要上传需求账户属性和等级，系统会尽可能满足等级需求。
//
// 开户账户申请信息
type OpenAccountInfo struct {
	// 需求等级, 需求等级。当账户属性为个人支付账户时，需要上传账户等级，建议传V3。 注：该字段表示商户请求的个人支付账户需求等级，真实开户结果以ACCP返回等级为准。
	AccountLevel AccountLevelEnum `json:"account_level"`
	// 账户属性, 账户属性。若该字段未上传，默认账户类型为账簿。账簿不能余额消费、代发。
	AccountType AccountTypeEnum `json:"account_type"`
}

// 开户基本信息, 开户基本信息
type AccountBasicInfo struct {
	// 地址, 地址
	Address string `json:"address"`
	// 发证机关, 发证机关
	IDAuthority *string `json:"id_authority,omitempty"`
	// 身份证国徽面, 身份证国徽面照片； 传入文件上传接口的doc_id；
	IDEmblem string `json:"id_emblem"`
	// 证件有效期, 证件到期日，格式：yyyyMMdd 长期有效则设置为：99991231
	IDExp string `json:"id_exp"`
	// 证件号码, 证件号码，需要加密
	IDNo string `json:"id_no"`
	// 身份证人像面照片, 身份证人像面照片； 传入文件上传接口的doc_id；
	IDPortrait string `json:"id_portrait"`
	// 证件签发日, 证件签发日，格式：yyyyMMdd
	IDStd string `json:"id_std"`
	// 证件类型, IDCARD 身份证
	IDType string `json:"id_type"`
	// 职业, 职业
	Occupation string `json:"occupation"`
	// 绑定手机号, 用户开户绑定手机号，需要加密
	RegPhone string `json:"reg_phone"`
	// 用户名称, 用户名称，需要加密
	UserName string `json:"user_name"`
}

// 开户绑卡信息, 开户绑卡信息
// 若合作银行非ACS，则linkedAcctInfo字段必传。
// 若上传该字段，在个人开户验证时会校验银行预留手机号下发的短信。
type NormalLinkedAcctInfo struct {
	// 绑定银行帐号, 个人用户绑定的银行卡号，需要加密
	LinkedAcctNo string `json:"linked_acct_no"`
	// 银行预留手机号, 银行预留手机号，需要加密
	LinkedPhone string `json:"linked_phone"`
}

// 商户编号, 商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
//
// 商户编号, 商户编号是商户在平台上开设的商户号码，为18位数字
//
// 子商户编号, 服务商模式使用
//
// 需求等级, 需求等级。当账户属性为个人支付账户时，需要上传账户等级，建议传V3。 注：该字段表示商户请求的个人支付账户需求等级，真实开户结果以ACCP返回等级为准。
type AccountLevelEnum string

const (
	V1 AccountLevelEnum = "V1"
	V2 AccountLevelEnum = "V2"
	V3 AccountLevelEnum = "V3"
)

// 商户编号, 商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
//
// 商户编号, 商户编号是商户在平台上开设的商户号码，为18位数字
//
// 子商户编号, 服务商模式使用
//
// 账户属性, 账户属性。若该字段未上传，默认账户类型为账簿。账簿不能余额消费、代发。
type AccountTypeEnum string

const (
	AccountBook              AccountTypeEnum = "ACCOUNT_BOOK"
	EnterprisePaymentAccount AccountTypeEnum = "ENTERPRISE_PAYMENT_ACCOUNT"
	PersonalPaymentAccount   AccountTypeEnum = "PERSONAL_PAYMENT_ACCOUNT"
)

// 是否同意开户协议, 是否同意开户协议。 同意：Y 不同意：N
type AgreeOpenAgreement string

const (
	AgreeOpen    AgreeOpenAgreement = "Y"
	DisAgreeOpen AgreeOpenAgreement = "N"
)

type NormalIndividualApplyResponse struct {
	// 商户号, 商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 系统唯一交易流水号, 系统唯一交易流水号
	PlatformTxno *string `json:"platform_txno,omitempty"`
	// 交易返回码, 交易返回码
	RetCode string `json:"ret_code"`
	// 交易返回描述, 交易返回描述
	RetMsg string `json:"ret_msg"`
	// 子商户编号, 商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	SubMchid string `json:"sub_mchid"`
	// 授权令牌, 授权令牌
	Token *string `json:"token,omitempty"`
	// 交易流水号, 商户系统唯一交易流水号
	TxnSeqno string `json:"txn_seqno"`
	// 商户用户唯一编号, 用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
	// 用户名称, 用户名称
	UserName string `json:"user_name"`
}

// 普通用户个人开户申请
func NormalIndividualApply(env, platformId, mchId, spNo string, data *NormalIndividualApplyRequest) (*NormalIndividualApplyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/openacct-apply-individual")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("个人开 户申请Response:", result)
	var red NormalIndividualApplyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
