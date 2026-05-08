package lianlianutils

import (
	"encoding/json"
	"fmt"
)

type ChangePasswordRequest struct {
	Timestamp   string `json:"timestamp"`
	OidPartner  string `json:"oid_partner"`
	UserID      string `json:"user_id"`
	Password    string `json:"password"`
	RandomKey   string `json:"random_key"`
	PasswordNew string `json:"password_new"`
}

type ChangePasswordResponse struct {
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	OidPartner string `json:"oid_partner"`
	UserID     string `json:"user_id"`
}

func ChangePassword(env string, data ChangePasswordRequest) (*ChangePasswordResponse, error) {
	url := GetApiUrl(env, "/v1/acctmgr/change-password")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("修改密码Response:", result)
	var red ChangePasswordResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
