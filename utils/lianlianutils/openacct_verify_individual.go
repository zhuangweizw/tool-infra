package lianlianutils

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"time"
)

// 个人用户开户申请请求结构体
type ReqOpenacctVerifyIndividual struct {
	Timestamp  string `json:"timestamp"`
	OidPartner string `json:"oid_partner"`
	UserId     string `json:"user_id"`
	TxnSeqno   string `json:"txn_seqno"`
	Token      string `json:"token"` // 令牌
	VerifyCode string `json:"verify_code"`
	Password   string `json:"password"`
	RandomKey  string `json:"random_key"`
}

type RedOpenacctVerifyIndividual struct {
	RetCode       string `json:"ret_code"`        // 返回码
	RetMsg        string `json:"ret_msg"`         // 返回消息
	OidPartner    string `json:"oid_partner"`     // 合作方订单号
	UserID        string `json:"user_id"`         // 用户ID
	TxnSeqno      string `json:"txn_seqno"`       // 交易流水号
	AccpTxno      string `json:"accp_txno"`       // ACCP 交易号
	OidUserno     string `json:"oid_userno"`      // 令牌
	UserStatus    string `json:"user_status"`     // 用户状态
	FaceVerifyUrl string `json:"face_verify_url"` //个人用户开户意愿链接(同时会下发短信通知到用户注册手机号上，用户通过人脸识别确认开户意愿。)
}

func OpenacctVerifyIndividual(env, oidPartner, userId, txnSeqno, token, verifyCode, password, randomKey string) (*RedOpenacctVerifyIndividual, error) {
	url := GetApiUrl(env, "v1/acctmgr/openacct-verify-individual")
	// 生成虚拟请求数据
	data := ReqOpenacctVerifyIndividual{
		Timestamp:  utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		OidPartner: oidPartner,
		UserId:     userId,
		TxnSeqno:   txnSeqno,
		Token:      token,
		VerifyCode: verifyCode,
		Password:   password,
		RandomKey:  randomKey,
	}
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return nil, fmt.Errorf("个人用户开户验证失败: %v", err.Error())
	}
	fmt.Println("个人用户开户验证响应数据: ", string(responseData))
	var red RedOpenacctVerifyIndividual
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
