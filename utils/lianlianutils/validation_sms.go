package lianlianutils

import (
	"encoding/json"
	"fmt"
)

// ValidationSMSRequest 交易二次短信验证请求结构体
type ValidationSMSRequest struct {
	Timestamp   string  `json:"timestamp"`
	OidPartner  string  `json:"oid_partner"`
	PayerType   string  `json:"payer_type"`
	PayerID     string  `json:"payer_id"`
	TxnSeqno    string  `json:"txn_seqno"`
	TotalAmount float64 `json:"total_amount"`
	Token       string  `json:"token"`
	VerifyCode  string  `json:"verify_code"`
}

// ValidationSMSResponse 交易二次短信验证响应结构体
type ValidationSMSResponse struct {
	RetCode        string `json:"ret_code"`
	RetMsg         string `json:"ret_msg"`
	OidPartner     string `json:"oid_partner"`
	UserID         string `json:"user_id"`
	TxnSeqno       string `json:"txn_seqno"`
	TotalAmount    string `json:"total_amount"`
	AccpTxno       string `json:"accp_txno,omitempty"`
	AccountingDate string `json:"accounting_date,omitempty"`
	FinishTime     string `json:"finish_time,omitempty"`
}

// 交易二次短信验证
func ValidationSMS(env string, data ValidationSMSRequest) (*ValidationSMSResponse, error) {
	url := GetApiUrl(env, "/v1/txn/validation-sms")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("短信验证Response:", result)
	var red ValidationSMSResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
