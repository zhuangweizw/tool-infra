package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type WithDrawApplyRequest struct {
	// 审核标识
	// y 需要提现确认
	// n 无需确认
	CheckFlag string `json:"check_flag,omitempty"`
	// 商户代收手续费金额，手续费金额，单位为元，精确到小数点后两位。会自动收取到商户的自有资金账户。不允许超过MAX（订单总金额的20%，10）
	FeeAmount float64 `json:"fee_amount,omitempty"`
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 提现结果通知地址
	NotifyURL string `json:"notify_url,omitempty"`
	// 订单总金额，该笔订单的资金总额，单位为RMB-元。 大于0的数字，精确到小数点后两位。 如：49.65
	OrderAmount float64 `json:"order_amount"`
	// 订单描述
	OrderInfo string `json:"order_info,omitempty"`
	// 订单有效时间，订单有效期，逾期将会关闭交易 单位：分钟，默认：3天
	// 注：提现确认有效时间，超期将关单
	PayExpire int64 `json:"pay_expire,omitempty"`
	// 到账类型
	//  "TRANS_NEXT_TIME"
	//	"TRANS_NORMAL"
	//	"TRANS_THIS_TIME" 实时到账
	PayTimeType string `json:"pay_time_type,omitempty"`
	// 收款方信息
	PayeeInfo *PayeeInfo `json:"payee_info"`
	// 付款方信息
	PayerInfo *PayerInfo `json:"payer_info"`
	// 风控信息
	RiskInfo string `json:"risk_info,omitempty"`
	// 子商户编号，服务商模式使用
	SubMchid string `json:"sub_mchid,omitempty"`
	// 商户订单号，商户系统唯一订单号
	TxnSeqno string `json:"txn_seqno"`
	// 商户支付订单时间
	TxnTime string `json:"txn_time"`
}

type WithDrawlRiskInfo struct {
	FrmsWareCategory string // 商品类目，固定值 "4016"
	GoodsName        string // 提现：用户提现
	UserID           string // 对应 user_info_mercht_userno
	RegisterTime     string // 用户注册时间，格式 yyyyMMddHHmmss
	BindPhone        string // 用户绑定手机号
}

// 收款方信息
type PayeeInfo struct {
	// 绑定银行账号，银行卡号必须在系统侧绑定过
	LinkedAcctno string `json:"linked_acctno,omitempty"`
	// 交易附言，提现交易附言，单笔金额大于等于5w必须提供
	Postscript string `json:"postscript,omitempty"`
}

// 提现/代发付款信息
type PayerInfo struct {
	// 委托协议号，免密提现/代发时需要
	PAPAgreeNo string `json:"pap_agree_no,omitempty"`
	// 支付密码
	Password string `json:"password,omitempty"`
	// 付款方账户类型
	// "MCHASSURE" 平台商户担保账户
	// "MCHCOUPON" 平台商户优惠券账户
	// "MCHFEE" 平台商户手续费账户
	// "MCHOWN" 平台商户自有资金账户
	// "USERDEFINED" 自定义账号（暂未生效）
	// "USEROWN" 用户账户
	// "VIRTUALFUND" 虚资金账户
	PayerAccttype string `json:"payer_accttype"`
	// 付款方标识
	PayerID string `json:"payer_id,omitempty"`
	// 付款方类型
	// MCH 商户
	// USER 用户
	PayerType string `json:"payer_type"`
	// 密码随机因子key
	RandomKey string `json:"random_key,omitempty"`
}

type WithdrawalApplyResponse struct {
	// 商户代收手续费金额，手续费金额，单位为元，精确到小数点后两位。会自动收取到商户的自有资金账户。不允许超过MAX（订单总金额的20%，10）
	FeeAmount float64 `json:"fee_amount"`
	// 商户编号，商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 订单总金额，该笔订单的资金总额，单位为RMB-元。 大于0的数字，精确到小数点后两位。 如：49.65
	OrderAmount string `json:"order_amount"`
	// 系统提现单号
	PlatformTxno PlatformTxno `json:"platform_txno,omitempty"`
	// 申请结果代码，0000表示提现申请成功，最终提现处理结果以异步通知接口为准； 8889表示提现申请待确认成功，需要调用提现确认完成提现创单申请；
	// 8888表示提现需要再次进行短信验证码校验
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 子商户编号
	SubMchid string `json:"sub_mchid,omitempty"`
	// 交易token，付授权令牌，当交易需要二次验证时，需要通过token调用《交易二次短信验证接口》
	Token    string `json:"token,omitempty"`
	TxnSeqno string `json:"txn_seqno"`
	// 所属用户编号
	UserID string `json:"user_id"`
}

// 平台订单号
type PlatformTxno struct {
	// 平台订单号，连连订单唯一编号
	PlatformTxno string `json:"platform_txno,omitempty"`
}

type WithdrawalCheckRequest struct {
	// 确认信息
	CheckInfo CheckInfo `json:"check_info"`
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 子商户编号，服务商模式使用
	SubMchid *string `json:"sub_mchid,omitempty"`
	// 待确认订单，待确认的提现商户单号/外部代发单号
	TxnSeqno string `json:"txn_seqno"`
}

// 确认信息
type CheckInfo struct {
	// 确认原因描述，订单确认通过或不通过的原因，商户可用视情况填写
	CheckReason *string `json:"check_reason,omitempty"`
	// 订单确认结果，若商户撤销该笔提现申请，需要调用确认不通过接口，否则直到该笔交易超时关单，资金都会冻结
	// ACCEPT 确认通过
	// CANCEL 确认不通过
	CheckResult string `json:"check_result"`
	// 订单确认操作员，操作确认的人员，商户可视情况填写
	CheckUser *string `json:"check_user,omitempty"`
}

type WithdrawalCheckResponse struct {
	// 手续费金额，手续费金额，单位为元，精确到小数点后两位。
	FeeAmount float64 `json:"fee_amount"`
	// 商户编号，商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 订单总金额，该笔订单的资金总额，单位为RMB-元。 大于0的数字，精确到小数点后两位。 如：49.65
	OrderAmount float64 `json:"order_amount"`
	// 系统提现单号
	PlatformTxno PlatformTxno `json:"platform_txno"`
	// 交易结果代码，0000表示确认完成，提现单创建成功，最终提现处理结果以异步通知接口为准
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 子商户编号
	SubMchid *string `json:"sub_mchid,omitempty"`
	TxnSeqno string  `json:"txn_seqno"`
}

type WithdrawalQueryRequest struct {
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 系统订单号
	PlatformTxno *PlatformTxno `json:"platform_txno,omitempty"`
	// 子商户编号，服务商模式使用
	SubMchid *string `json:"sub_mchid,omitempty"`
	// 商户订单号，系统订单号与商户订单号二选一
	TxnSeqno string `json:"txn_seqno"`
}

type WithdrawalQueryResponse struct {
	// 上账账期，出金成功时返回
	AccountDate *string `json:"account_date,omitempty"`
	// 提现失败原因，失败或退汇时描述原因
	FailReason string `json:"fail_reason"`
	// 商户编号，商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 订单总金额，该笔订单的资金总额，单位为RMB-元。 大于0的数字，精确到小数点后两位。 如：49.65
	OrderAmount float64 `json:"order_amount"`
	// 订单描述
	OrderInfo *string `json:"order_info,omitempty"`
	// 到账类型
	// "TRANS_NEXT_TIME" 次日到账
	// "TRANS_THIS_TIME" 实时到账 DEFAULT
	// "TRANS_NORMAL"  两小时到账
	PayTimeType string `json:"pay_time_type"`
	// 收款方信息
	PayeeInfo QueryPayeeInfo `json:"payee_info"`
	// 交易结果代码，见码表
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 子商户编号
	SubMchid string `json:"sub_mchid,omitempty"`
	// 商户订单号，商户系统唯一订单号
	TxnSeqno string `json:"txn_seqno"`
	// 提现结果
	//"CANCEL" 退汇
	//"CHECKING" 待确认
	//"FAILURE" 失败
	//"PROCESSING" 处理中
	//"SUCCESS" 成功
	TxnStatus string `json:"txn_status"`
	// 商户支付订单时间
	TxnTime string `json:"txn_time"`
	// 所属用户编号
	UserID string `json:"user_id"`
}

// 收款方信息
type QueryPayeeInfo struct {
	// 户名
	BankAcctname string `json:"bank_acctname"`
	// 收款银行账号
	BankAcctno string `json:"bank_acctno"`
	// 交易附言，提现交易附言，单笔金额大于等于5w必须提供
	Postscript *string `json:"postscript,omitempty"`
	// 代发用途，代发交易用途
	TxnPurpose *string `json:"txn_purpose,omitempty"`
}

type WithdrawApplyNotifyRequest struct {
	// 上账账期
	AccountDate string `json:"account_date,omitempty"`
	// 提现失败原因，失败或退汇时描述原因
	FailReason string `json:"fail_reason"`
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 订单总金额，该笔订单的资金总额，单位为RMB-元。 大于0的数字，精确到小数点后两位。 如：49.65
	OrderAmount string `json:"order_amount"`
	// 系统提现单号
	PlatformTxno PlatformTxno `json:"platform_txno"`
	// 子商户编号，服务商模式使用
	SubMchid string `json:"sub_mchid,omitempty"`
	// 商户提现单号
	TxnSeqno string `json:"txn_seqno"`
	// 提现结果
	TxnStatus string `json:"txn_status"`
}

// 提现交易状态。 SUCCESS:交易成功 FAILURE:交易失败 CANCEL：退汇 CHECKING：待确认 提现最终结果以此为准，商户按该字段值进行后续业务逻辑处理。
const (
	WithdrawCancel     = "CANCEL"
	WithdrawChecking   = "CHECKING"
	WithdrawFailure    = "FAILURE"
	WithdrawProcessing = "PROCESSING"
	WithdrawSuccess    = "SUCCESS" //成功
)

// 提现申请
func WithdrawalApply(env, platformId, mchId, spNo string, data *WithDrawApplyRequest) (*WithdrawalApplyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/txn/withdrawal")
	fmt.Printf("llianpay提现申请:%v", url)
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连提现申请申请Response:", result)
	var red WithdrawalApplyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}

// 提现确认
func WithdrawalCheck(env, platformId, mchId, spNo string, data *WithdrawalCheckRequest) (*WithdrawalCheckResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/txn/withdrawal-check")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连提现申请申请Response:", result)
	var red WithdrawalCheckResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}

// 提现查询
func WithdrawalQuery(env, platformId, mchId, spNo string, data *WithdrawalQueryRequest) (*WithdrawalQueryResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/txn/withdrawal-query")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连提现申请申请Response:", result)
	var red WithdrawalQueryResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
