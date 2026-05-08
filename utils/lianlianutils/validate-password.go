package lianlianutils

import (
	"encoding/json"
	"fmt"
)

// 支付密码校验请求结构体
type ValidatePasswordRequest struct {
	Timestamp  string `json:"timestamp"`
	OidPartner string `json:"oid_partner"`
	UserID     string `json:"user_id"`
	RandomKey  string `json:"random_key"`
	Password   string `json:"password"`
}

// 支付密码校验响应结构体
type ValidatePasswordResponse struct {
	OidPartner string `json:"oid_partner"`
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	UserID     string `json:"user_id"`
}

// 支付密码校验
// 此接口提供校验开户时设置的支付密码的功能。
func ValidatePassword(env string, data ValidatePasswordRequest) (*ValidatePasswordResponse, error) {
	url := GetApiUrl(env, "/v1/acctmgr/validate-password")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("验证密码Response:", result)
	var red ValidatePasswordResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
