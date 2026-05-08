package lianlianutils

import (
	"encoding/json"
	"fmt"
)

type FindPasswordVerifyRequest struct {
	Timestamp  string `json:"timestamp"`
	OidPartner string `json:"oid_partner"`
	UserID     string `json:"user_id"`
	Token      string `json:"token"`
	VerifyCode string `json:"verify_code"`
	RandomKey  string `json:"random_key"`
	Password   string `json:"password"`
}

type FindPasswordVerifyResponse struct {
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	OidPartner string `json:"oid_partner"`
	UserID     string `json:"user_id"`
}

func FindPasswordVerify(env string, data FindPasswordVerifyRequest) (*FindPasswordVerifyResponse, error) {
	url := GetApiUrl(env, "/v1/acctmgr/find-password-verify")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("找回密码Response:", result)
	var red FindPasswordVerifyResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
