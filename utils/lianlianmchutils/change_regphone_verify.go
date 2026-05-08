package lianlianmchutils

import (
	"encoding/json"
	"github.com/sirupsen/logrus"
)

type ChangeRegPhoneVerifyRequest struct {
	MchId      string `json:"mch_id"`
	SubMchid   string `json:"sub_mchid"`
	UserId     string `json:"user_id"`
	TxnSeqno   string `json:"txn_seqno"`
	Token      string `json:"token"`
	VerifyCode string `json:"verify_code"`
}

type ChangeRegPhoneVerifyResponse struct {
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	OidPartner string `json:"oid_partner"`
	UserId     string `json:"user_id"`
	TxnSeqno   string `json:"txn_seqno"`
	AccpTxno   string `json:"accp_txno"`
}

func ChangeRegPhoneVerify(env, mchId string, data ChangeRegPhoneVerifyRequest) (*ChangeRegPhoneVerifyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/change-regphone-verify")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", mchId, "", jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		logrus.Errorf("修改注册手机号验证请求失败: %v", err.Error())
	}
	result := string(responseData)
	logrus.Warn("修改注册手机号验证Response:", result)
	var red ChangeRegPhoneVerifyResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		logrus.Errorf("修改注册手机号验证反序列化响应数据失败: %v", err.Error())
		return nil, err
	}
	return &red, nil
}
