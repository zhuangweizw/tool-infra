package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type FindPasswordApplyRequest struct {
	MchId        string `json:"mch_id"`
	SubMchid     string `json:"sub_mchid"`
	UserId       string `json:"user_id"`
	LinkedAcctno string `json:"linked_acctno"`
	//RiskItem     string `json:"risk_item"`
}

type FindPasswordApplyResponse struct {
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	MchId string `json:"mch_id"`
	SubMchid     string `json:"sub_mchid"`
	UserId     string `json:"user_id"`
	Token      string `json:"token"`
	RegPhone   string `json:"reg_phone"`
}

func FindPasswordApply(env, mchId string, data *FindPasswordApplyRequest) (*FindPasswordApplyResponse, error) {
	url := GetApiUrl(env, "/v1/accp/acctmgr/find-password-apply")
	fmt.Printf("llianpay找回密码申请URL:%v", url)
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", mchId, "", jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("找回密码申请Response:", result)
	var red FindPasswordApplyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
