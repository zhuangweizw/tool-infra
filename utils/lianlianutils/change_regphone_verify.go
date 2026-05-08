package lianlianutils

import (
	"encoding/json"
	"fmt"
)

type ChangeRegPhoneVerifyRequest struct {
	Timestamp     string `json:"timestamp"`
	OidPartner    string `json:"oid_partner"`
	UserId        string `json:"user_id"`
	TxnSeqno      string `json:"txn_seqno"`
	Token         string `json:"token"`
	VerifyCodeNew string `json:"verify_code_new"`
}

type ChangeRegPhoneVerifyResponse struct {
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	OidPartner string `json:"oid_partner"`
	UserId     string `json:"user_id"`
	TxnSeqno   string `json:"txn_seqno"`
	AccpTxno   string `json:"accp_txno"`
}

func ChangeRegPhoneVerify(env string, data ChangeRegPhoneVerifyRequest) (*ChangeRegPhoneVerifyResponse, error) {
	url := GetApiUrl(env, "/v1/acctmgr/change-regphone-verify")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("修改注册手机号验证Response:", result)
	var red ChangeRegPhoneVerifyResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
