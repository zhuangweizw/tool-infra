package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type SecuredConfirmRequest struct {
	// 确认订单信息
	ConfirmOrderInfo ConfirmOrderInfo `json:"confirm_orderInfo"`
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 原订单信息，待担保确认的订单
	OriginalOrderInfo OriginalOrderInfo `json:"original_orderInfo"`
	// 确认收款方信息，确认方式是ALL时，无需指定
	PayeeInfo []SecuredPayeeInfo `json:"payee_info,omitempty"`
	// 用户号，原交易付款用户号
	UserID string `json:"user_id,omitempty"`
}

// 确认订单信息
type ConfirmOrderInfo struct {
	// 确认方式
	// "ALL" 全订单金额一次性确认（创单时指定了收款方）
	// "PART" 订单金额部分多次确认
	ConfirmMode string `json:"confirm_mode"`
	// 优惠券金额，优惠券后置模式
	CouponAmount float64 `json:"coupon_amount,omitempty"`
	// 确认总金额
	OrderAmount float64 `json:"order_amount"`
	// 商户订单号，商户系统唯一确认订单号
	TxnSeqno string `json:"txn_seqno"`
	// 商户支付订单时间
	TxnTime string `json:"txn_time"`
}

// 原订单信息，待担保确认的订单
type OriginalOrderInfo struct {
	// 订单金额
	OrderAmount float64 `json:"order_amount"`
	// 原支付订单流水号
	TxnSeqno string `json:"txn_seqno"`
}

type SecuredPayeeInfo struct {
	// 收款方确认金额，收款方确认金额，单位为元，精确到小数点后两位
	PayeeAmount float64 `json:"payee_amount"`
	// 收款方ID，该收款方必须是担保支付时指定的user_id
	PayeeID string `json:"payee_id"`
	// 收款方类型
	// MCH 商户
	// USER 用户
	PayeeType string `json:"payee_type"`
}

type SecuredConfirmResponse struct {
	// 消费者用户标识
	CUserID string `json:"c_user_id,omitempty"`
	// 商户编号
	MchID string `json:"mch_id"`
	// 确认总金额
	OrderAmount string `json:"order_amount"`
	// 确认系统订单号
	PlatformTxno string `json:"platform_txno"`
	// 交易结果代码，见码表
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 商户确认订单号
	TxnSeqno string `json:"txn_seqno"`
	// 收单商户标识
	UserID string `json:"user_id"`
}

// 确认系统订单号
//
// 平台订单号
type SecuredPlatformTxno struct {
	// 平台订单号，连连订单唯一编号
	PlatformTxno string `json:"platform_txno,omitempty"`
}

// 担保确认
func SecuredConfirm(env, platformId, mchId, spNo string, data *SecuredConfirmRequest) (*SecuredConfirmResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/txn/secured-confirm")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连担保确认Response:", result)
	var red SecuredConfirmResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}

type CancelSecuredPaymentRequest struct {
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 子商户编号，服务商模式使用
	SubMchid string `json:"sub_mchid,omitempty"`
	// 商户担保确认单号，商户希望被撤销的担保确认单号
	TxnSeqno string `json:"txn_seqno"`
}

type CancelSecuredPaymentResponse struct {
	// 消费者用户标识
	CUserID string `json:"c_user_id,omitempty"`
	// 商户编号
	MchID string `json:"mch_id"`
	// 交易结果代码，见码表
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 商户确认订单号
	TxnSeqno string `json:"txn_seqno"`
	// 收单商户标识
	UserID string `json:"user_id"`
}

func CancelSecuredPayment(env, platformId, mchId, spNo string, data *CancelSecuredPaymentRequest) (*CancelSecuredPaymentResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/txn/cancel-secured-payment")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连取消担保确认Response:", result)
	var red CancelSecuredPaymentResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
