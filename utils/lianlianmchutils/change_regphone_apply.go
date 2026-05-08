package lianlianmchutils

import (
	"encoding/json"
	"github.com/sirupsen/logrus"
)

type ChangeRegPhoneApplyRequest struct {
	MchId       string `json:"mch_id"`
	UserId      string `json:"user_id"`
	TxnSeqno    string `json:"txn_seqno"`
	TxnTime     string `json:"txn_time"`
	NotifyUrl   string `json:"notify_url"`
	RiskItem    string `json:"risk_item,omitempty"`
	RegPhone    string `json:"reg_phone"`
	RegPhoneNew string `json:"reg_phone_new"`
	Password    string `json:"password"`
	RandomKey   string `json:"random_key"`
}

type ChangeRegPhoneApplyResponse struct {
	RetCode      string `json:"ret_code"`
	RetMsg       string `json:"ret_msg"`
	MchId        string `json:"mch_id"`
	UserId       string `json:"user_id"`
	TxnSeqno     string `json:"txn_seqno"`
	PlatformTxno string `json:"platform_txno"`
	Token        string `json:"token"`
}

func ChangeRegPhoneApply(env, mchId string, data ChangeRegPhoneApplyRequest) (*ChangeRegPhoneApplyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/change-regphone-apply")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", mchId, "", jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		logrus.Error("response err:", err)
	}
	result := string(responseData)
	logrus.Warn("修改注册手机申请Response:", result)
	var red ChangeRegPhoneApplyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		logrus.Errorf("修改注册手机号反序列化响应数据失败:", err.Error())
		return nil, err
	}
	return &red, nil
}
