package lianlianutils

import (
	"encoding/json"
	"fmt"
)

type ReqModifyUserInfoEnterprise struct {
	Timestamp  string                    `json:"timestamp"`
	OidPartner string                    `json:"oid_partner"`
	UserId     string                    `json:"user_id"`
	TxnSeqno   string                    `json:"txn_seqno"`
	TxnTime    string                    `json:"txn_time"`
	NotifyUrl  string                    `json:"notify_url"`
	UpdateInfo string                    `json:"update_info"`
	BasicInfo  ModifyEnterPriseBasicInfo `json:"basicInfo"`
}

type ModifyEnterPriseBasicInfo struct {
	UserName    string `json:"user_name"`
	IdExp       string `json:"id_exp"`
	RegEmail    string `json:"reg_email"`
	UnifiedCode string `json:"unified_code"`
}

type RedModifyUserInfoEnterprise struct {
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	OidPartner string `json:"oid_partner"`
	TxnSeqno   string `json:"txn_seqno"`
	AccpTxno   string `json:"accp_txno"`
	Remark     string `json:"remark"`
}

func ModifyUserInfoEnterprise(env string, data ReqModifyUserInfoEnterprise) (*RedModifyUserInfoEnterprise, error) {
	url := GetApiUrl(env, "v1/acctmgr/modify-userinfo-enterprise")
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("序列化请求数据失败: %v", err.Error())
	}
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return nil, fmt.Errorf("修改企业信息请求失败: %v", err.Error())
	}
	var red RedModifyUserInfoEnterprise
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
