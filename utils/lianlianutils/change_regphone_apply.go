package lianlianutils

import (
	"encoding/json"
	"fmt"
)

type ChangeRegPhoneApplyRequest struct {
	Timestamp   string `json:"timestamp"`
	OidPartner  string `json:"oid_partner"`
	UserId      string `json:"user_id"`
	TxnSeqno    string `json:"txn_seqno"`
	TxnTime     string `json:"txn_time"`
	NotifyUrl   string `json:"notify_url"`
	RiskItem    string `json:"risk_item"`
	RegPhone    string `json:"reg_phone"`
	RegPhoneNew string `json:"reg_phone_new"`
	Password    string `json:"password"`
	RandomKey   string `json:"random_key"`
}

type ChangeRegPhoneApplyResponse struct {
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	OidPartner string `json:"oid_partner"`
	UserId     string `json:"user_id"`
	TxnSeqno   string `json:"txn_seqno"`
	AccpTxno   string `json:"accp_txno"`
	Token      string `json:"token"`
}

func ChangeRegPhoneApply(env string, data ChangeRegPhoneApplyRequest) (*ChangeRegPhoneApplyResponse, error) {
	url := GetApiUrl(env, "/v1/acctmgr/change-regphone-apply")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("修改注册手机申请Response:", result)
	var red ChangeRegPhoneApplyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
