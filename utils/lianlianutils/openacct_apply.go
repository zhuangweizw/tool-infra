package lianlianutils

import (
	"encoding/json"
	"fmt"
)

// 连连支付个人用户
// 风险控制参数结构体（示例，根据实际风险控制要求构建）
type RiskItem struct {
	// 这里根据连连支付风险控制要求添加具体字段
}

// 基本信息结构体
type BasicInfo struct {
	RegPhone    string `json:"reg_phone"`    //绑定手机号
	UserName    string `json:"user_name"`    //用户名称
	IdType      string `json:"id_type"`      //证件类型
	IdNo        string `json:"id_no"`        //证件号码
	IdExp       string `json:"id_exp"`       //证件有效期
	IdStd       string `json:"id_std"`       //证件签发日
	IdAuthority string `json:"id_authority"` //发证机关，证件签发机关
	AreaCode    string `json:"area_code"`    //地区码
	Address     string `json:"address"`      //用户住址
	Occupation  string `json:"occupation"`   //职业
	IdEmblem    string `json:"id_emblem"`    //身份证国徽面原件照片
	IdPortrait  string `json:"id_portrait"`  //身份证人像面原件照片
}

// 开户绑卡信息结构体
type LinkedAcctInfo struct {
	LinkedAcctno string `json:"linked_acctno"` //绑定银行账号。个人用户绑定的银行卡号
	LinkedPhone  string `json:"linked_phone"`  //银行预留手机号
}

// 开户账户申请信息结构体
type AccountInfo struct {
	AccountType      string `json:"account_type"`       //账户属性
	AccountNeedLevel string `json:"account_need_level"` //需求等级 建议传V3
}

// 个人用户开户申请请求结构体
type ReqOpenAcctApplyIndividual struct {
	Timestamp          string         `json:"timestamp"`
	OidPartner         string         `json:"oid_partner"`
	UserId             string         `json:"user_id"`
	TxnSeqno           string         `json:"txn_seqno"`
	TxnTime            string         `json:"txn_time"`
	NotifyUrl          string         `json:"notify_url"`
	RiskItem           RiskItem       `json:"risk_item,omitempty"`
	AgreeOpenAgreement string         `json:"agree_open_agreement,omitempty"`
	BasicInfo          BasicInfo      `json:"basicInfo"`
	LinkedAcctInfo     LinkedAcctInfo `json:"linkedAcctInfo,omitempty"`
	AccountInfo        AccountInfo    `json:"accountInfo,omitempty"`
}

type RedAcctApplyIndividual struct {
	RetCode    string `json:"ret_code"`    // 返回码
	RetMsg     string `json:"ret_msg"`     // 返回消息
	OidPartner string `json:"oid_partner"` // 合作方订单号
	UserID     string `json:"user_id"`     // 用户ID
	UserName   string `json:"user_name"`   // 用户名
	TxnSeqno   string `json:"txn_seqno"`   // 交易流水号
	AccpTxno   string `json:"accp_txno"`   // ACCP 交易号
	Token      string `json:"token"`       // 令牌
}

// OpenacctApplyIndividual 发起个人用户开户申请请求
// 文档地址：https://open.lianlianpay.com/docs/accp/accpstandard/openacct-apply-individual.html
// 参数：
//
//	data: OpenAcctApplyIndividualRequest 类型的请求数据，包含开户申请所需的所有信息。
//
// 返回值：
//
//	如果请求成功，返回 nil；如果请求失败，返回错误信息。
//
// 说明：
//
//	该函数向连连支付的个人用户开户申请接口发送 POST 请求，以申请开设个人用户账户。
//	函数首先生成请求的 URL，然后构造并发送 JSON 格式的请求数据。
//	如果请求成功，函数将尝试解析响应数据，并返回解析后的结果。
//	如果在请求过程中发生任何错误，函数将返回相应的错误信息。
func OpenacctApplyIndividual(env string, data ReqOpenAcctApplyIndividual) (*RedAcctApplyIndividual, error) {
	url := GetApiUrl(env, "v1/acctmgr/openacct-apply-individual")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return nil, fmt.Errorf("个人用户开户申请失败: %v", err.Error())
	}
	fmt.Println("返回:", string(responseData))
	var red RedAcctApplyIndividual
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
