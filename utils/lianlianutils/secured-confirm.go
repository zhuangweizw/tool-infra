package lianlianutils

import (
	"encoding/json"
	"fmt"
)

// Request 表示担保交易确认的请求结构体
type SecuredConfirmRequest struct {
	Timestamp         string                    `json:"timestamp"`
	OidPartner        string                    `json:"oid_partner"`
	UserID            string                    `json:"user_id"`
	ConfirmMode       string                    `json:"confirm_mode"`
	OriginalOrderInfo OriginalOrderInfo         `json:"originalOrderInfo"`
	ConfirmOrderInfo  ConfirmOrderInfo          `json:"confirmOrderInfo"`
	PayeeInfo         []SecuredConfirmPayeeInfo `json:"payeeInfo,omitempty"`
}

// OriginalOrderInfo 原商户订单信息结构体
type OriginalOrderInfo struct {
	TxnSeqno    string  `json:"txn_seqno"`
	TotalAmount float64 `json:"total_amount"`
}

// ConfirmOrderInfo 确认订单信息结构体
type ConfirmOrderInfo struct {
	ConfirmSeqno  string  `json:"confirm_seqno"`
	ConfirmTime   string  `json:"confirm_time"`
	ConfirmAmount float64 `json:"confirm_amount"`
	CouponAmount  float64 `json:"coupon_amount,omitempty"`
	OrderInfo     string  `json:"order_info,omitempty"`
}

// PayeeInfo 确认收款方信息结构体
type SecuredConfirmPayeeInfo struct {
	PayeeID         string  `json:"payee_id,omitempty"`
	PayeeType       string  `json:"payee_type,omitempty"`
	PayeeOidPartner string  `json:"payee_oid_partner,omitempty"`
	PayeeAmount     float64 `json:"payee_amount,omitempty"`
}

// Response 表示担保交易确认的响应结构体
type SecuredConfirmResponse struct {
	RetCode         string `json:"ret_code"`
	RetMsg          string `json:"ret_msg"`
	OidPartner      string `json:"oid_partner"`
	UserID          string `json:"user_id"`
	TxnSeqno        string `json:"txn_seqno"`
	TotalAmount     string `json:"total_amount,omitempty"`
	AccpTxno        string `json:"accp_txno,omitempty"`
	AccpConfirmTxno string `json:"accp_confirm_txno,omitempty"`
}

// 担保交易确认
func SecuredConfirm(env string, data SecuredConfirmRequest) (*SecuredConfirmResponse, error) {
	url := GetApiUrl(env, "/v1/txn/secured-confirm")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("担保交易确认Response:", result)
	var red SecuredConfirmResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
