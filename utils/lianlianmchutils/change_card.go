package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type ChangeCardApplyRequest struct {
	// 开户绑卡信息，开户绑卡信息
	LinkedAcctInfo LinkedAcctInfo `json:"linked_acct_info"`
	// 商户号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 异步通知地址，交易结果异步通知接收地址，建议HTTPS协议
	NotifyURL string `json:"notify_url"`
	// 支付密码，支付密码。6-12位的字母、数字，不可以是连续或者重复的数字和字母，正则：^[a-zA-Z0-9]{6,12}$。 通过密码控件加密成密文传输。
	Password string `json:"password"`
	// 密码随机因子key，密码随机因子key。随机因子获取接口返回，或弹框控件回调函数返回。
	RandomKey string `json:"random_key"`
	// 风险控制参数，风险控制参数。连连风控部门要求商户统一传入风险控制参数字段，字段值为json 字符串的形式。传入示例及要求见风险控制说明。
	RiskItem string `json:"risk_item,omitempty"`
	// 交易流水号，商户系统唯一交易流水号
	TxnSeqno string `json:"txn_seqno"`
	// 商户系统交易时间，商户系统交易时间。 格式：yyyyMMddHHmmss。
	TxnTime string `json:"txn_time"`
	// 商户用户唯一编号，用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
}

type ChangeCardApplyResponse struct {
	// 新绑卡协议号，新绑卡协议号，交易成功，绑定账户类型为企业对公户返回
	LinkedAgrtno string `json:"linked_agrtno"`
	// 商户号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 系统唯一交易流水号，请求受理成功时返回。系统唯一交易流水号
	PlatformTxno string `json:"platform_txno,omitempty"`
	// 交易返回码，交易返回码
	RetCode string `json:"ret_code"`
	// 交易返回描述，交易返回描述
	RetMsg string `json:"ret_msg"`
	// 授权令牌，请求受理成功时返回。授权令牌。绑定账户类型是法人银行卡时验证使用，有效期30分钟。
	Token string `json:"token,omitempty"`
	// 交易流水号，商户系统唯一交易流水号
	TxnSeqno string `json:"txn_seqno"`
	// 商户用户唯一编号，用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
}

type ChangeCardApplyNotifyRequest struct {
	// 操作类型，操作类型。LINKEDACCT_CHANGE_ENPR：企业更换绑定银行账号。
	Action Action `json:"action"`
	// 绑卡协议号，绑卡协议号
	LinkedAgrtno string `json:"linked_agrtno,omitempty"`
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 平台订单号
	PlatformTxno PlatformTxno `json:"platform_txno"`
	// 操作结果，操作结果。SUCCESS。
	Result string `json:"result"`
	// 子商户编号，服务商模式使用
	SubMchid string `json:"sub_mchid,omitempty"`
	// 商户订单号，商户系统唯一订单号
	TxnSeqno string `json:"txn_seqno"`
}

// 操作类型，操作类型。LINKEDACCT_CHANGE_ENPR：企业更换绑定银行账号。
type Action string

const (
	LinkedacctChangeEnpr Action = "LINKEDACCT_CHANGE_ENPR"
	LinkedacctInd        Action = "LINKEDACCT_IND"
	UnlinkedacctInd      Action = "UNLINKEDACCT_IND"
)

// 更换绑卡申请
func ChangeCardApply(env, mchId, spNo string, data *ChangeCardApplyRequest) (*ChangeCardApplyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/changecard-apply")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连更换绑卡申请Response:", result)
	var red ChangeCardApplyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}

type ChangeCardVerifyRequest struct {
	// 绑卡协议号，绑卡协议号。若配置需要小额打款验证，则必传。
	LinkedAgrtno string `json:"linked_agrtno,omitempty"`
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 小额打款验证金额，小额打款验证金额。若配置为需要小额打款验证，则必传，单位：元。
	PayAmount string `json:"pay_amount,omitempty"`
	// 子商户编号，服务商模式使用
	SubMchid string `json:"sub_mchid,omitempty"`
	// 授权令牌，申请接口返回的交易授权令牌
	Token string `json:"token"`
	// 交易流水号，商户系统唯一交易流水号，与申请接口相同
	TxnSeqno string `json:"txn_seqno"`
	// 商户用户唯一编号，用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
	// 手机短信验证码，手机短信验证码
	VerifyCode string `json:"verify_code"`
}

type ChangeCardVerifyResponse struct {
	// 绑卡协议号，绑卡协议号
	LinkedAgrtno *string `json:"linked_agrtno,omitempty"`
	MchID        string  `json:"mch_id"`
	// 系统交易单号，系统交易单号
	PlatformTxno *string `json:"platform_txno,omitempty"`
	// 交易返回码，交易返回码
	RetCode string `json:"ret_code"`
	// 交易返回描述，交易返回描述
	RetMsg   string `json:"ret_msg"`
	SubMchid string `json:"sub_mchid"`
	// 商户系统唯一交易流水号，商户系统唯一交易流水号
	TxnSeqno string `json:"txn_seqno"`
	// 商户用户唯一编号，商户用户唯一编号。用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户。
	UserID string `json:"user_id"`
}

// 更换绑卡验证
func ChangeCardVerify(env, mchId, spNo string, data *ChangeCardVerifyRequest) (*ChangeCardVerifyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/changecard-verify")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连更换绑卡验证Response:", result)
	var red ChangeCardVerifyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}

type UnlinkedAcctApplyRequest struct {
	// 绑定银行账号，绑定银行账号。
	LinkedAcctNo string `json:"linked_acct_no"`
	// 商户号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 异步通知地址，交易结果异步通知接收地址，建议HTTPS协议
	NotifyURL string `json:"notify_url"`
	// 支付密码，支付密码。6-12位的字母、数字，不可以是连续或者重复的数字和字母，正则：^[a-zA-Z0-9]{6,12}$。 通过密码控件加密成密文传输。
	Password string `json:"password"`
	// 密码随机因子key，密码随机因子key。随机因子获取接口返回，或弹框控件回调函数返回。
	RandomKey string `json:"random_key"`
	// 交易流水号，商户系统唯一交易流水号
	TxnSeqno string `json:"txn_seqno"`
	// 商户系统交易时间，商户系统交易时间。 格式：yyyyMMddHHmmss。
	TxnTime string `json:"txn_time"`
	// 商户用户唯一编号，用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
}

type UnlinkedAcctApplyResponse struct {
	// 商户号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 系统唯一交易流水号，请求受理成功时返回。系统唯一交易流水号
	PlatformTxno string `json:"platform_txno,omitempty"`
	// 交易返回码，交易返回码
	RetCode string `json:"ret_code"`
	// 交易返回描述，交易返回描述
	RetMsg string `json:"ret_msg"`
	// 交易流水号，商户系统唯一交易流水号
	TxnSeqno string `json:"txn_seqno"`
	// 商户用户唯一编号，用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
}

// 个人用户解绑银行卡
func UnlinkedAcctApply(env, mchId, spNo string, data *UnlinkedAcctApplyRequest) (*UnlinkedAcctApplyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/unlinkedacct-apply")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连解绑银行卡申请Response:", result)
	var red UnlinkedAcctApplyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
