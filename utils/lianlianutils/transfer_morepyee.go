package lianlianutils

import (
	"encoding/json"
	"fmt"
)

//https://open.lianlianpay.com/docs/accp/accpstandard/transfer-morepyee.html
//内部代发申请
//用户/平台商户A将账户可用余额代发至用户/平台商户B可用余额账户，收款方可传多个，业务场景为佣金代发、红包奖励代发、供应商货款付款等。

type TransferMorepyeeRequest struct {
	Timestamp          string              `json:"timestamp"`           //时间戳
	OidPartner         string              `json:"oid_partner"`         //商户号，ACCP系统分配给平台商户的唯一编号
	NotifyURL          string              `json:"notify_url"`          //交易结果异步通知接收地址，建议HTTPS协议。
	FundsFlag          string              `json:"funds_flag"`          //垫资标识
	DirectionalpayFlag string              `json:"directionalpay_flag"` //定向支付标识
	ContinuouslyFlag   string              `json:"continuously_flag"`   //连续代发标识。
	RiskItem           string              `json:"risk_item"`           //风险控制参数
	OrderInfo          TransferOrderInfo   `json:"order_info"`
	PayerInfo          TransferPayerInfo   `json:"payer_info"`
	PayeeInfo          []TransferPayeeInfo `json:"payee_info"`
}

type TransferOrderInfo struct {
	TxnSeqno    string  `json:"txn_seqno"` //商户系统唯一交易流水号。由商户自定义。
	TxnTime     string  `json:"txn_time"`
	TotalAmount float64 `json:"total_amount"`
	TxnPurpose  string  `json:"txn_purpose"`
	OrderInfo   string  `json:"order_info"`
	Postscript  string  `json:"postscript"`
}

type TransferPayerInfo struct {
	PayerType     string `json:"payer_type"`               //收款方类型。 1：个人 2：企业
	PayerId       string `json:"payer_id"`                 //收款方ID
	PayerAcctType string `json:"payer_accttype,omitempty"` //收款方账户类型
	Password      string `json:"password,omitempty"`       //支付密码。
	RandomKey     string `json:"random_key,omitempty"`     //密码因子
	PapAgreeNo    string `json:"pap_agree_no,omitempty"`   //协议号
}

type TransferPayeeInfo struct {
	PayeeType     string `json:"payee_type"`     //收款方类型。 1：个人 2：企业
	PayeeId       string `json:"payee_id"`       //收款方ID
	PayeeAcctType string `json:"payee_accttype"` //收款方账户类型
	PayeeAmount   string `json:"payee_amount"`   //收款金额。单位：元，精确到小数点后两位。
}

type TransferMorepyeeResponse struct {
	RetCode        string `json:"ret_code"`
	RetMsg         string `json:"ret_msg"`
	OidPartner     string `json:"oid_partner"`
	UserId         string `json:"user_id"`
	Token          string `json:"token"`           //支付授权令牌，有效期30分钟。当交易需要二次验证的时候，需要通过token调用调用交易二次短信验证接口
	TotalAmount    string `json:"total_amount"`    //订单总金额，单位为元，精确到小数点后两位。
	TxnSeqno       string `json:"txn_seqno"`       //商户系统唯一交易流水号。
	AccpTxno       string `json:"accp_txno"`       //ACCP系统交易单号。
	AccountingDate string `json:"accounting_date"` //交易成功日期
}

func TransferMorepyee(env string, data TransferMorepyeeRequest) (*TransferMorepyeeResponse, error) {
	url := GetApiUrl(env, "/v1/txn/transfer-morepyee")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("代发Response:", result)
	var red TransferMorepyeeResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
