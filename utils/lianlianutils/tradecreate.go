package lianlianutils

import (
	"encoding/json"
	"fmt"
)

type TradecreateRequest struct {
	Timestamp  string `json:"timestamp"`   //必传
	OidPartner string `json:"oid_partner"` //必传
	TxnType    string `json:"txn_type"`    //必传。交易类型。
	//用户充值：USER_TOPUP
	//商户充值：MCH_TOPUP
	//普通消费：GENERAL_CONSUME
	//担保消费：SECURED_CONSUME
	//注意：当使用余额、优惠券、银行卡等组合支付方式且收款方为多个时，选择担保消费：SECURED_CONSUME
	//注意：电商行业必须接担保消费模式
	UserId    string    `json:"user_id"`    //用户在商户系统中的唯一编号。交易类型非商户充值时必传。
	UserType  string    `json:"user_type"`  //用户类型。默认：注册用户。	注册用户：REGISTERED	匿名用户：ANONYMOUS
	NotifyUrl string    `json:"notify_url"` //交易结果异步通知接收地址，建议HTTPS协议。
	ReturnUrl string    `json:"return_url"` //交易返回地址，支付结果页面返回地址。默认返回方式为post请求。	若想更改为get请求，可在返回地址增加jump=page字段，例如:https://open.lianlianpay.com?jump=page
	OrderInfo OrderInfo `json:"orderInfo"`  //商户订单信息orderInfo
	//StoreInfo StoreInfo   `json:"store_info,omitempty" ` //门店信息详情store_info[可选]
	PayeeInfo []PayeeInfo `json:"payeeInfo,omitempty"` //收款方信息规则。根据txn_type设置收款方信息规则
}
type OrderInfo struct {
	TxnSeqno     string  `json:"txn_seqno"`       //必传
	TxnTime      string  `json:"txn_time"`        //必传
	TotalAmount  float64 `json:"total_amount"`    //必传.订单总金额，单位为元，精确到小数点后两位。
	FeeAmount    float64 `json:"fee_amount"`      //手续费金额。单位为元，精确到小数点后两位。会自动收取到平台商户的自有资金账户。金额设定支持低于订单总金额的20%，或者低于10元但不高于订单金额
	OrderInfo    string  `json:"order_info"`      //订单信息，在查询API和支付通知中原样返回，可作为自定义参数使用。
	GoodsName    string  `json:"goods_name"`      //商品描述信息。
	GoodsUrl     string  `json:"goods_url"`       //订单及商品展示地址。
	CouponPayMod string  `json:"coupon_pay_mode"` //优惠券支付模式：默认，CONSUME_SUCCESS_PAY。
	//CONSUME_SUCCESS_PAY：支付成功后，转到担保账户。
	//SECURED_CONFIRM_AUTO：担保确认后转到担保账户，优惠券金额由系统计算。
	//SECURED_CONFIRM_SUBMIT：担保确认后转到担保账户，优惠券金额由商户上送。
	//门店信息详情store_info[可选]
}
type StoreInfo struct {
	StoreId   string `json:"store_id"`   //门店编号。
	StoreName string `json:"store_name"` //门店名称。
}

// 根据txn_type设置收款方信息规则
// USER_TOPUP：用户充值不接受上送收款方，系统默认充值到user_id对应的用户账户
// MCH_TOPUP：平台商户充值时必须指定收款账户类型，充值入账到指定类型账户
// GENERAL_CONSUME：必须上送收款方，且不可更改
type PayeeInfo struct {
	PayeeId       string `json:"payee_id"`        //必传.收款方标识，收款方为用户时，为用户user_id，收款方为平台商户时，取平台商户号。
	PayeeType     string `json:"payee_type"`      //必传.收款方类型。	用户：USER	平台商户：MERCHANT
	PayeeAccttype string `json:"payee_acct_type"` //收款方账户类型。交易类型为商户充值时必须指定充值入账账户类型：
	//用户账户：USEROWN
	//平台商户自有资金账户：MCHOWN
	//平台商户优惠券账户：MCHCOUPON
	//平台商户手续费账户：MCHFEE
	PayeeAmount float64 `json:"payee_amount"` //必传.收款金额。单位：元，精确到小数点后两位
	PayeeMemo   string  `json:"payee_memo"`   //收款备注信息。
}

type OrderInfoStr struct {
	UnitId    string `json:"unit_id"`
	OrderId   string `json:"order_id"`
	PaymentId string `json:"payment_id"`
}

// 定义结构体
type TradeCreateResponse struct {
	RetCode     string `json:"ret_code"`
	RetMsg      string `json:"ret_msg"`
	OidPartner  string `json:"oid_partner"`
	UserId      string `json:"user_id"`
	TotalAmount string `json:"total_amount"`
	TxnSeqno    string `json:"txn_seqno"`
	AccpTxno    string `json:"accp_txno"`
}

// 统一创单
func TradeCreate(env string, data TradecreateRequest) (*TradeCreateResponse, error) {
	url := GetApiUrl(env, "/v1/txn/tradecreate")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("统一创单Response:", result)
	var red TradeCreateResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
