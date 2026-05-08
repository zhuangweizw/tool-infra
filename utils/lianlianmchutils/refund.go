package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type RefundRequest struct {
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 商户退款订单号，商户系统唯一订单号
	RefundSeqno string `json:"refund_seqno"`
	// 商户退款订单时间，格式：YYYYMMDDH24MISS  14位数字，精确到秒
	RefundTime string `json:"refund_time"`
	// 商户支付订单号，原交易支付订单号
	TxnSeqno string `json:"txn_seqno"`
	// 交易日期，支付交易发生日期，格式：YYYYMMDD
	TxnDate string `json:"txn_date,omitempty"`
	// 退款原因描述，用户填写退款原因
	RefundReason string `json:"refund_reason,omitempty"`
	// 退款金额，退款金额，单位为RMB-元。
	// 大于0的数字，精确到小数点后两位。
	// 如：49.65。需要小于原支付订单可退款金额
	RefundAmount string `json:"refund_amount"`
	// 结果通知地址，支付平台在退款成功后通知商户服务端的地址
	NotifyURL string `json:"notify_url"`
	// 退款支付方式信息，当非账户模式时，可不传
	RefundMethodInfos []RefundMethodInfo `json:"refund_method_infos,omitempty"`
	// 退款原收款方信息，当非账户模式时，可不传
	PayeeRefundInfos []PayeeRefundInfo `json:"payee_refund_infos,omitempty"`
}

type PayeeRefundInfo struct {
	// 收款方账户类型，USEROWN: 用户账户
	// MCHOWN: 平台商户自有资金账户
	// MCHCOUPON: 平台商户优惠券账户
	// MCHFEE: 平台商户手续费账户
	// MCHASSURE: 平台商户担保账户
	PayeeAccttype string `json:"payee_accttype"`
	// 收款方金额，收款方金额，单位元，保留二位小数
	PayeeAmount string `json:"payee_amount"`
	// 收款方备注，收款方备注
	PayeeMemo string `json:"payee_memo,omitempty"`
	// 收款方类型，MCH:商户  USER:用户
	PayeeType string `json:"payee_type"`
	// 收款方用户id
	PayeeUid string `json:"payee_uid,omitempty"`
}

type RefundMethodInfo struct {
	// 金额
	Amount string `json:"amount"`
	// 支付方式
	PayType string `json:"pay_type"`
}

type RefundResponse struct {
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 平台退款订单号，连连订单唯一编号：如2011030900001098
	PlatformRefundno string `json:"platform_refundno"`
	// 交易金额，该笔订单的资金总额，单位为RMB-元。
	// 大于0的数字，精确到小数点后两位。
	// 如：49.65
	RefundAmount string `json:"refund_amount"`
	// 商户唯一订单号，商户系统唯一订单号
	RefundSeqno string `json:"refund_seqno"`
	// 交易结果代码，0000 见返回码
	RetCode string `json:"ret_code"`
	// 交易结果描述，交易成功
	RetMsg string `json:"ret_msg"`
}

type RefundNotify struct {
	// 账务日期，系统账务日期，交易成功时返回格式：YYYYMMDD
	AccountDate string `json:"account_date,omitempty"`
	// 实退金额，该笔订单的资金总额，单位为RMB-元。 大于0的数字，精确到小数点后两位。 如：49.65
	ActuallyAmount float64 `json:"actually_amount,omitempty"`
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 平台退款订单号，连连订单唯一编号：如2011030900001098
	PlatformRefundno string `json:"platform_refundno"`
	// 退款金额，该笔订单的资金总额，单位为RMB-元。 大于0的数字，精确到小数点后两位。 如：49.65
	RefundAmount float64 `json:"refund_amount "`
	// 商户退款订单号，商户系统唯一订单号
	RefundSeqno string `json:"refund_seqno"`
	// 退款结果，SUCCESS-成功 FAILURE-失败
	RefundStatus string `json:"refund_status,omitempty"`
}

// 退款申请
func RefundApply(env, mchId, spNo string, data *RefundRequest) (*RefundResponse, error) {
	url := "https://openapi.lianlianpay.com/mch/v1/ipay/refund"
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连退款申请申请Response:", result)
	var red RefundResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
