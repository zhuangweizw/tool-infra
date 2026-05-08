package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type FindPasswordVerifyRequest struct {
	MchId        string `json:"mch_id"`
	SubMchid     string `json:"sub_mchid"`
	UserId       string `json:"user_id"`
	Token      string `json:"token"`
	VerifyCode string `json:"verify_code"`
	Password   string `json:"password"`
	RandomKey  string `json:"random_key"`
}

type FindPasswordVerifyResponse struct {
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	MchId string `json:"mch_id"`
	SubMchid     string `json:"sub_mchid"`
	UserId     string `json:"user_id"`
}

func FindPasswordVerify(env, mchId string, data *FindPasswordVerifyRequest) (*FindPasswordVerifyResponse, error) {
	url := GetApiUrl(env, "/v1/accp/acctmgr/find-password-verify")
	fmt.Printf("llianpay找回密码验证URL:%v", url)
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", mchId, "", jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("找回密码验证Response:", result)
	var red FindPasswordVerifyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
