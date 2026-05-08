package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

// ValidationSMSRequest 交易二次短信验证请求结构体
type ValidationSMSRequest struct {
	MchID string `json:"mch_id"`
	// 交易token，交易申请接口响应的token
	Token string `json:"token"`
	// 商户订单号，商户系统唯一订单号
	TxnSeqno string `json:"txn_seqno"`
	// 短信验证码，交易验证码
	VerifyCode string `json:"verify_code"`
}

// ValidationSMSResponse 交易二次短信验证响应结构体
type ValidationSMSResponse struct {
	AccountDate *string `json:"account_date,omitempty"`
	// 商户编号，商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 订单总金额，该笔订单的资金总额，单位为RMB-元。 大于0的数字，精确到小数点后两位。 如：49.65
	OrderAmount  string `json:"order_amount"`
	PlatformTxno string `json:"platform_txno"`
	// 交易结果代码，见码表
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 子商户编号
	SubMchid *string `json:"sub_mchid,omitempty"`
	// 商户订单号，商户系统唯一订单号
	TxnSeqno string `json:"txn_seqno"`
	// 所属用户编号
	UserID string `json:"user_id"`
}

// 交易二次短信验证
func ValidationSMS(env, mchId string, data *ValidationSMSRequest) (*ValidationSMSResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/txn/validation-sms")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", mchId, "", jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("账户短信验证Response:", result)
	var red ValidationSMSResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
