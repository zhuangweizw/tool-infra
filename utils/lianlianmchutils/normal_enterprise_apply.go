package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type NormalEnterpriseApplyRequest struct {
	// 商户号, 商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 商户用户唯一编号, 用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
	// 交易流水号, 商户系统唯一交易流水号
	TxnSeqno string `json:"txn_seqno"`
	// 商户系统交易时间, 商户系统交易时间。 格式：yyyyMMddHHmmss。
	TxnTime string `json:"txn_time"`
	// 异步通知地址, 交易结果异步通知接收地址，建议HTTPS协议
	NotifyURL string `json:"notify_url"`
	// 风险控制参数, 风险控制参数。连连风控部门要求商户统一传入风险控制参数字段，字段值为json 字符串的形式。传入示例及要求见风险控制说明。
	RiskItem string `json:"risk_item,omitempty"`
	// 是否同意开户协议, 是否同意开户协议。 同意：Y 不同意：N
	AgreeOpenAgreement AgreeOpenAgreement `json:"agree_open_agreement,omitempty"`
	// 开户基本信息, 开户基本信息
	BasicInfo BasicInfo `json:"basic_info"`
	// 开户绑卡信息, 开户绑卡信息
	LinkedAcctInfo LinkedAcctInfo `json:"linked_acct_info"`
	// 企业法定代表人信息, 企业法定代表人信息
	LegalreptInfo LegalreptInfo `json:"legalrept_info"`
	// 企业联系人信息, 企业联系人信息
	ContactsInfo ContactsInfo `json:"contacts_info,omitempty"`
	// 企业经营信息, 企业经营信息
	BusinessInfo EnterpriseBusinessInfo `json:"business_info"`
	// 受益所有人信息, 受益所有人信息
	UboInfo []UboInfo `json:"ubo_info,omitempty"`
	// 开户账户申请信息, 接入前可向连连市场咨询合作银行类别。 当合作银行为连连ACS时，需要上传需求账户属性和等级，系统会尽可能满足等级需求。
	// 若合作银行非ACS，则accountInfo字段无需传送。
	AccountInfo AccountInfo `json:"account_info"`
	// 密码, 密码。6-12位的字母、数字，不可以是连续或者重复的数字和字母，正则：^[a-zA-Z0-9]{6,12}$。
	// 绑定账户类型为企业对公户时必传，为法人银行卡时可在开户验证时输入。 密码和随机因子key需同时出现。 通过密码控件加密成密文传输。
	Password *string `json:"password,omitempty"`
	// 密码随机因子key, 密码随机因子key。随机因子获取接口返回，或弹框控件回调函数返回。 绑定账户类型为企业对公户时必传，为法人银行卡时可在开户验证时输入。
	// 密码和随机因子key需同时出现。
	RandomKey *string `json:"random_key,omitempty"`
}

// 开户账户申请信息, 接入前可向连连市场咨询合作银行类别。 当合作银行为连连ACS时，需要上传需求账户属性和等级，系统会尽可能满足等级需求。
// 若合作银行非ACS，则accountInfo字段无需传送。
type AccountInfo struct {
	// 账户属性, 账户属性。若该字段未上传，默认账户类型为账簿。账簿不能余额消费、代发。
	AccountType AccountType `json:"account_type"`
}

// 开户基本信息, 开户基本信息
type BasicInfo struct {
	// 企业营业地址, 企业营业地址
	Address string `json:"address"`
	// 证件到期日, 证件到期日，格式：yyyyMMdd 长期有效则设置为：99991231
	IDExp string `json:"id_exp"`
	// 证件号码, 证件号码
	IDNo string `json:"id_no"`
	// 证件签发日, 证件签发日，格式：yyyyMMdd
	IDStd string `json:"id_std"`
	// 证件类型, 企业用户固定为,统一社会信用代码证： BUSINESS_LICENCE
	IDType string `json:"id_type"`
	// 注册邮箱, 注册邮箱
	RegEmail string `json:"reg_email"`
	// 用户开户绑定手机号, 用户开户绑定手机号
	RegPhone string `json:"reg_phone"`
	// 企业用户统一社会信用代码证照片, 企业用户统一社会信用代码证照片; 传入文件上传接口的doc_id；
	UnifiedCode string `json:"unified_code"`
	// 用户名称, 用户名称
	UserName string `json:"user_name"`
}

// 企业经营信息, 企业经营信息
type EnterpriseBusinessInfo struct {
	// 证件核准日, 证件核准日。格式：yyyyMMdd
	ApproveDate string `json:"approve_date,omitempty"`
	// 经营范围, 经营范围
	BusinessScope string `json:"business_scope,omitempty"`
	// 成立日期,  成立日期。格式：yyyyMMdd
	EstablishDate string `json:"establish_date,omitempty"`
	// 行业代码, 行业代码
	IndustryCode string `json:"industry_code"`
	// 注册资本, 注册资本，单位：万元
	RegisteredCapital string `json:"registered_capital,omitempty"`
	// 企业规模 , 企业规模 BIGGER 大规模 MIDDLE 中等规模 SMALL 小规模
	Scale string `json:"scale,omitempty"`
}

// 企业联系人信息, 企业联系人信息
type ContactsInfo struct {
	// 身份证国徽面, 联系人身份证国徽面照片； 传入文件上传接口的doc_id；
	ContactsIDEmblem string `json:"contacts_id_emblem,omitempty"`
	// 联系人身份证到期日, 联系人身份证到期日，格式：yyyyMMdd 长期有效则设置为：99991231
	ContactsIDExp string `json:"contacts_id_exp,omitempty"`
	// 联系人证件号, 联系人身份证号 加密
	ContactsIDNo string `json:"contacts_id_no,omitempty"`
	// 身份证人像面, 企业用户法人身份证人像面照片； 传入文件上传接口的doc_id；
	ContactsIDPortrait string `json:"contacts_id_portrait,omitempty"`
	// 联系人身份证签发日, 联系人身份证签发日，格式：yyyyMMdd
	ContactsIDStd string `json:"contacts_id_std,omitempty"`
	// 联系人证件类型, 默认“ID_CARD”
	ContactsIDType string `json:"contacts_id_type,omitempty"`
	// 联系人姓名, 联系人/被授权人姓名 加密
	ContactsName string `json:"contacts_name,omitempty"`
	// 联系人手机号, 联系人/被授权人手机号 加密
	ContactsPhone string `json:"contacts_phone,omitempty"`
}

// 企业法定代表人信息, 企业法定代表人信息
type LegalreptInfo struct {
	// 身份证国徽面, 企业用户法人身份证国徽面照片； 传入文件上传接口的doc_id；
	LegalreptIDEmblem string `json:"legalrept_id_emblem"`
	// 法定代表人证件有效期, 法定代表人身份证到期日，格式：yyyyMMdd 长期有效则设置为：99991231
	LegalreptIDExp string `json:"legalrept_id_exp"`
	// 法定代表人证件号, 法定代表人证件号
	LegalreptIDNo string `json:"legalrept_id_no"`
	// 身份证人像面, 企业用户法人身份证人像面照片； 传入文件上传接口的doc_id；
	LegalreptIDPortrait string `json:"legalrept_id_portrait"`
	// 法定代表人证件签发日, 法定代表人身份证签发日，格式：yyyyMMdd
	LegalreptIDStd string `json:"legalrept_id_std"`
	// 法人代表证件类型, 参见‘证件类型’ 默认“IDCARD”
	LegalreptIDType string `json:"legalrept_id_type"`
	// 法定代表人姓名, 法定代表人姓名
	LegalreptName string `json:"legalrept_name"`
	// 法定代表人手机号, 法定代表人手机号
	LegalreptPhone string `json:"legalrept_phone"`
}

// 开户绑卡信息, 开户绑卡信息
type LinkedAcctInfo struct {
	// 绑定银行帐号, 企业用户绑定的银行帐号或法人卡号 需要加密
	LinkedAcctNo   string `json:"linked_acct_no"`
	LinkedAcctName string `json:"linked_acct_name"`
	// 绑定账户类型, 企业对公户： BANK_ACCOUNT_CORPORATE ： 企业对公卡 BANK_ACCOUNT_PERSONAL_LEGAL：法人卡
	LinkedAcctType string `json:"linked_acct_type"`
	// 银行编码, 绑定账户类型为企业对公户必输
	LinkedBankCode string `json:"linked_bank_code"`
	// 对公账户开户行名, 企业用户绑定账户开户支行名称 绑定账户类型为企业对公户必输
	LinkedBrbankName string `json:"linked_brbank_name"`
	// 对公账户开户行号, 企业用户开户行行号，绑定账户类型为企业对公户必输
	LinkedBrbankNo string `json:"linked_brbank_no"`
	// 银行预留手机号, 绑定账户类型为法人银行卡必输 需要加密
	LinkedPhone string `json:"linked_phone"`
}

type UboInfo struct {
	// 地址, 地址
	UboAddress string `json:"ubo_address,omitempty"`
	// 证明文件, 受益所有人其他证明文件,开启跨境业务时这个字段必填
	UboEvidence string `json:"ubo_evidence,omitempty"`
	// 身份证国徽面, 证件类型为身份证必输； 传入文件上传接口的doc_id
	UboIDEmblem string `json:"ubo_id_emblem,omitempty"`
	// 证件有效期, 证件到期日，格式：yyyyMMdd 长期有效则设置为：99991231
	UboIDExp string `json:"ubo_id_exp"`
	// 证件号码, 证件号码 需要加密
	UboIDNo string `json:"ubo_id_no"`
	// 身份证人像面, 证件类型为身份证必输； 传入文件上传接口的doc_id
	UboIDPortrait string `json:"ubo_id_portrait,omitempty"`
	// 证件签发日期, 证件签发日，格式：yyyyMMdd
	UboIDStd string `json:"ubo_id_std"`
	// 证件类型, 证件类型。
	UboIDType string `json:"ubo_id_type"`
	// 受益人名称, 受益人名称 需要加密
	UboName string `json:"ubo_name"`
	// 受益人名称拼音, 受益人名称拼音
	UboNameEn string `json:"ubo_name_en"`
	// 受益人手机号, 受益人手机号 需要加密
	UboPhone string `json:"ubo_phone"`
	// 受益所有人类型, 受益所有人：ubo 实控人：uac 股东：shareholder
	UboType string `json:"ubo_type"`
	// 统一社会信用代码证 三证合一证件照, 统一社会信用代码证 三证合一证件照
	UboUnifiedCode string `json:"ubo_unified_code,omitempty"`
}

// 账户属性, 账户属性。若该字段未上传，默认账户类型为账簿。账簿不能余额消费、代发。
type AccountType string

// 绑定账户类型, 企业对公户： BANK_ACCOUNT_CORPORATE ： 企业对公卡 BANK_ACCOUNT_PERSONAL_LEGAL：法人卡
type LinkedAcctType string

type NormalEnterpriseApplyResponse struct {
	// 商户号, 商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 系统唯一交易流水号, 请求受理成功时返回。系统唯一交易流水号
	PlatformTxno *string `json:"platform_txno,omitempty"`
	// 交易返回码, 交易返回码
	RetCode string `json:"ret_code"`
	// 交易返回描述, 交易返回描述
	RetMsg string `json:"ret_msg"`
	// 授权令牌, 请求受理成功时返回。授权令牌。绑定账户类型是法人银行卡时验证使用，有效期30分钟。
	Token *string `json:"token,omitempty"`
	// 交易流水号, 商户系统唯一交易流水号
	TxnSeqno string `json:"txn_seqno"`
	// 商户用户唯一编号, 用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
	// 用户状态, 用户状态
	UserStatus *UserStatus `json:"user_status,omitempty"`
}

// 用户状态, 用户状态
type UserStatus string

const (
	ActivatePending    UserStatus = "ACTIVATE_PENDING"
	ActivatePendingNew UserStatus = "ACTIVATE_PENDING_NEW"
	Cancel             UserStatus = "CANCEL"
	CheckPending       UserStatus = "CHECK_PENDING"
	Normal             UserStatus = "NORMAL"
	Pause              UserStatus = "PAUSE"
	WaitCheck          UserStatus = "WAIT_CHECK"
)

// 企业开户申请
func NormalEnterpriseApply(env, platformId, mchId, spNo string, data *NormalEnterpriseApplyRequest) (*NormalEnterpriseApplyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/enterprise-register/apply")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("企业开户申请Response:", result)
	var red NormalEnterpriseApplyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
