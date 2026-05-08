package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type NormalEnterpriseVerifyRequest struct {
	// 商户编号, 商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 密码, 密码
	Password string `json:"password"`
	// 密码随机因子key, 通过【通用接口-随机因子获取】接口获取
	RandomKey string `json:"random_key"`
	// 子商户编号, 服务商模式使用
	SubMchid *string `json:"sub_mchid,omitempty"`
	// 授权令牌, 申请接口返回的交易授权令牌
	Token string `json:"token"`
	// 交易流水号, 商户系统唯一交易流水号，与申请接口相同
	TxnSeqno string `json:"txn_seqno"`
	// 商户用户唯一编号, 用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
	// 手机短信验证码, 手机短信验证码
	VerifyCode string `json:"verify_code"`
}

type NormalEnterpriseVerifyResponse struct {
	MchID string `json:"mch_id"`
	// 开户意愿链接, 开户意愿链接
	OpenAccountWillURL *string `json:"open_account_will_url,omitempty"`
	// 系统交易单号, 系统交易单号
	PlatformTxno *string `json:"platform_txno,omitempty"`
	// 交易返回码, 交易返回码
	RetCode string `json:"ret_code"`
	// 交易返回描述, 交易返回描述
	RetMsg   string `json:"ret_msg"`
	SubMchid string `json:"sub_mchid"`
	// 商户系统唯一交易流水号
	TxnSeqno string `json:"txn_seqno"`
	// 用户状态, 用户状态
	UserStatus *UserStatus `json:"user_status,omitempty"`
}

// 企业开户验证
func NormalEnterpriseVerify(env, platFormId, mchId, spNo string, data *NormalEnterpriseVerifyRequest) (*NormalEnterpriseVerifyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/openacct-verify-enterprise")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platFormId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("企业开户验证Response:", result)
	var red NormalEnterpriseVerifyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
