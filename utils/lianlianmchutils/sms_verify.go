package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type SmsVerifyRequest struct {
	// 商户编号
	MchID string `json:"mch_id"`
	// 子商户编号
	SubMchid string `json:"sub_mchid,omitempty"`
	// 签约授权令牌
	Token string `json:"token"`
	// 用户唯一编号
	UserID string `json:"user_id"`
	// 验证码
	VerifyCode string `json:"verify_code"`
}

type SmsVerifyResponse struct {
	// 账期
	AccountDate string `json:"account_date,omitempty"`
	// 绑卡协议号
	AgreeNo string `json:"agree_no,omitempty"`
	// 商户编号
	MchID string `json:"mch_id"`
	// 支付订单金额
	OrderAmount string `json:"order_amount"`
	// 支付信息
	Payload string `json:"payload,omitempty"`
	// 平台支付订单号
	PlatformTxno string `json:"platform_txno"`
	// 交易结果代码
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 商户支付订单号
	TxnSeqno string `json:"txn_seqno"`
}

func SmsVerify(env, oidPartner string, data *SmsVerifyRequest) (*SmsVerifyResponse, error) {
	url := "https://openapi.lianlianpay.com/mch/v1/ipay/smsverify"
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", oidPartner, "", jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("交易验证Response:", result)
	var red SmsVerifyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
