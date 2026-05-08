package lianlianutils

import (
	"encoding/json"
	"fmt"
)

//https://open.lianlianpay.com/docs/accp/accpstandard/accp-blockTrade.html
//余额消费
//①请求统一支付创单接口,txn_type选择普通消费类型，user_type上传REGISTERED（注册用户）；
//②请求余额支付接口，risk_item传入风控参数，需上传连连账户密码，密码使用密控件加密后传输，密码需要使用密控件加密后传输，在使用密码控件前需要请求随机因子接口，进行参数获取。请求成功后会返回token，并向用户注册手机下发短信验证码；
//③请求交易二次短信验证接口进行支付确认；
//④异步通知响应处理。

type PaymentBalanceRequest struct {
	Timestamp          string    `json:"timestamp"`               //时间戳
	OidPartner         string    `json:"oid_partner"`             //商户号，ACCP系统分配给平台商户的唯一编号
	TxnSeqno           string    `json:"txn_seqno"`               //商户系统唯一交易流水号。由商户自定义。
	TotalAmount        float64   `json:"total_amount"`            //订单总金额，单位为元，精确到小数点后两位。
	CouponAmount       float64   `json:"coupon_amount,omitempty"` //优惠券金额，单位为元，精确到小数点后两位。
	DirectionalpayFlag string    `json:"directionalpay_flag"`     //定向支付标识。标识该笔交易是否是约定收款方的定向支付，默认：N。Y：定向支付 N：普通支付
	RiskItem           string    `json:"risk_item"`               //风险控制参数。连连风控部门要求商户统一传入风险控制参数字段，字段值为json 字符串的形式。
	PayerInfo          PayerInfo `json:"payerInfo"`
}

// RiskItemParams 连连支付风险参数结构体
type RiskItemParams struct {
	//基础类风控参数
	FrmsWareCategory     string `json:"frms_ware_category"`      //商品类目。 详见商品类目表。
	UserInfoMerchtUserno string `json:"user_info_mercht_userno"` //商户用户唯一标识。 商户系统中对用户的唯一编号， 可与支付请求时的user_id相同。
	UserInfoBindPhone    string `json:"user_info_bind_phone"`    //用户绑定手机号。 如商户确实没有收集的， 需要与连连技术支持特殊说明。（接入微信支付的商户，若未强制绑定手机号，在商户无法获取用户手机号的情况下，该参数可不传）
	UserInfoDtRegister   string `json:"user_info_dt_register"`   //注册时间。用户在商户系统中的注册时间， 格式须为yyyyMMddHHmmss， 24小时制。
	GoodsName            string `json:"goods_name"`              //商品名称
	//api风控参数当商户获得连连的审批后使用收款类API发起支付请求时， 须传入API调用必传风控参数，并且需要给用户展示连连的用户支付服务协议。
	FrmsClientChnl string `json:"frms_client_chnl"`
	FrmsIpAddr     string `json:"frms_ip_addr"`
	UserAuthFlag   string `json:"user_auth_flag"`
	RepayAuthFlag  string `json:"repay_auth_flag"`
}

type PayerInfo struct {
	UserId    string `json:"user_id"`    //用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户。由商户自定义。
	Password  string `json:"password"`   //支付密码
	RandomKey string `json:"random_key"` //密码随机因子key
}

type PaymentBalanceResponse struct {
	RetCode     string `json:"ret_code"`
	RetMsg      string `json:"ret_msg"`
	OidPartner  string `json:"oid_partner"`
	UserId      string `json:"user_id"`
	Token       string `json:"token"`        //支付授权令牌，有效期30分钟。当交易需要二次验证的时候，需要通过token调用调用交易二次短信验证接口
	TotalAmount string `json:"total_amount"` //订单总金额，单位为元，精确到小数点后两位。
	TxnSeqno    string `json:"txn_seqno"`    //商户系统唯一交易流水号。
	AccpTxno    string `json:"accp_txno"`    //ACCP系统交易单号。
}

// 余额支付
func PaymentBalance(env string, data PaymentBalanceRequest) (*PaymentBalanceResponse, error) {
	url := GetApiUrl(env, "/v1/txn/payment-balance")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("余额支付Response:", result)
	var red PaymentBalanceResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
