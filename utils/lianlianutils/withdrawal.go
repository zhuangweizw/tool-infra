package lianlianutils

import (
	"encoding/json"
	"fmt"
)

// WithdrawalRequest 提现申请请求结构体
type WithdrawalRequest struct {
	Timestamp    string              `json:"timestamp" // 时间戳，格式yyyyMMddHHmmss，HH以24小时为准，与连连服务器的时间（北京时间）之间的误差不能超过30分钟`
	OidPartner   string              `json:"oid_partner" // 商户号，ACCP系统分配给平台商户的唯一编号`
	NotifyUrl    string              `json:"notify_url,omitempty" // 交易结果异步通知接收地址，建议HTTPS协议，可选`
	PayExpire    string              `json:"pay_expire,omitempty" // 订单有效期，逾期将会关闭交易。单位：分钟，默认3天；建议最短失效时间间隔大于5分钟；注：提现确认有效时间，超期将关单`
	RiskItem     string              `json:"risk_item" // 风险控制参数。连连风控部门要求商户统一传入风险控制参数字段，字段值为json字符串的形式。传入示例及要求见风险控制说明`
	LinkedAcctno string              `json:"linked_acctno,omitempty" // 绑定银行账号。个人用户可绑定多张银行卡，提现时可指定具体的卡号或者对应的绑卡协议号，二者选其一提供；企业用户建议上传，若为空则以默认绑定提现银行账号为准`
	LinkedAgrtno string              `json:"linked_agrtno,omitempty" // 绑卡协议号。个人用户可绑定多张银行卡，提现时可指定具体的卡号或者对应的绑卡协议号，二者选其一提供；企业用户建议上传，若为空则以默认绑定提现银行账号为准`
	FundsFlag    string              `json:"funds_flag,omitempty" // 垫资标识。标识该笔提现交易是否支持平台商户垫资，适用于用户提现业务场景。默认：N，Y：支持垫资，N：不支持垫资`
	CheckFlag    string              `json:"check_flag,omitempty" // 审核标识。标识该笔订单是否需要审核，默认:N，Y:需要提现确认，N：无需提现确认`
	PayTimeType  string              `json:"pay_time_type,omitempty" // 到账类型。TRANS_THIS_TIME :实时到账，TRANS_NORMAL :普通到账（2小时内），TRANS_NEXT_TIME :次日到账，默认：实时到账`
	OrderInfo    WithdrawalOrderInfo `json:"orderInfo" // 商户订单信息`
	PayerInfo    WithdrawalPayerInfo `json:"payerInfo" // 付款方信息`
}

// OrderInfo 商户订单信息结构体
type WithdrawalOrderInfo struct {
	TxnSeqno    string  `json:"txn_seqno" // 商户系统唯一交易流水号。由商户自定义`
	TxnTime     string  `json:"txn_time" // 商户系统交易时间，格式：yyyyMMddHHmmss`
	TotalAmount float64 `json:"total_amount" // 订单总金额，单位为元，精确到小数点后两位`
	FeeAmount   float64 `json:"fee_amount,omitempty" // 手续费金额。单位为元，精确到小数点后两位。会自动收取到平台商户的自有资金账户。支持低于订单总金额的20%，或者低于10元但不高于订单金额`
	OrderInfo   string  `json:"order_info,omitempty" // 订单信息。用于订单说明，透传返回`
	Postscript  string  `json:"postscript,omitempty" // 交易附言。提现交易附言。单笔金额大于等于5w必须提供。特殊字符会被过滤，单个字符过滤的正则表达式为[^a-zA-Z0-9\\u4e00-\\u9fa5-_]`
}

// PayerInfo 付款方信息结构体
type WithdrawalPayerInfo struct {
	PayerType     string `json:"payer_type" // 付款方类型。用户：USER，平台商户：MERCHANT`
	PayerId       string `json:"payer_id" // 付款方标识。付款方为用户时设置user_id，付款方为商户时设置平台商户号`
	PayerAccttype string `json:"payer_accttype,omitempty" // 付款方账户类型。付款方类型为商户时需要指定平台商户账户类型。USEROWN：用户自有可用账户，MCHOWN：平台商户自有可用账户`
	Password      string `json:"password,omitempty" // 支付密码。用户提现时必须，通过密码控件加密成密文传输`
	RandomKey     string `json:"random_key,omitempty" // 密码随机因子key。随机因子获取接口返回，或者弹框控件回调函数返回`
	PapAgreeNo    string `json:"pap_agree_no,omitempty" // 委托代发协议号。用户在ACCP开通的委托提现协议号，通过用户委托协议签约接口获取，授权免密提现时必输。该字段需要RSA公钥加密传输`
}

// WithdrawalResponse 提现响应结构体
type WithdrawalResponse struct {
	RetCode     string `json:"ret_code" // 请求结果代码。0000表示提现申请成功，最终提现处理结果以异步通知为准；8889表示提现申请待确认成功，需要调用提现确认完成提现创单申请；8888表示提现需要再次信息短信验证码校验`
	RetMsg      string `json:"ret_msg" // 请求结果描述`
	OidPartner  string `json:"oid_partner" // ACCP系统分配给平台商户的唯一编号`
	UserId      string `json:"user_id,omitempty" // 请求受理成功时返回用户编号。商户系统内对用户的唯一编码，可以为自定义字符串，加密密文或者邮箱等可以唯一定义用户的标识`
	TxnSeqno    string `json:"txn_seqno" // 商户系统唯一交易流水号`
	TotalAmount string `json:"total_amount" // 订单总金额，单位为元，精确到小数点后两位`
	FeeAmount   string `json:"fee_amount,omitempty" // 手续费金额，单位为元，精确到小数点后两位。会自动收取到平台商户的自有资金账户。不允许超过订单总金额的20%`
	AccpTxno    string `json:"accp_txno,omitempty" // ACCP系统交易单号，请求受理成功时返回`
	Token       string `json:"token,omitempty" // 支付授权令牌，有效期30分钟。当交易需要二次验证的时候，需要通过token调用交易二次短信验证接口`
}

// 提现申请
func Withdrawal(env string, data WithdrawalRequest) (*WithdrawalResponse, error) {
	url := GetApiUrl(env, "/v1/txn/withdrawal")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("提现申请Response:", result)
	var red WithdrawalResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
