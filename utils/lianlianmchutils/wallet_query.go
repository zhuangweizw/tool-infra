package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type QueryAccountInfoRequest struct {
	// 账务日期，账务日期，格式yyyyMMdd。若传入，则表示查日终余额；若不传，则表示查当前实时余额。
	DateAcct string `json:"date_acct"`
	// 商户号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 商户用户唯一编号，用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id,omitempty"`
	// 用户类型，用户类型。 INNERMERCHANT:商户 INNERUSER：个人用户 INNERCOMPANY：企业用户
	UserType string `json:"user_type"`
}

type QueryAccountInfoResponse struct {
	AcctList []AcctList `json:"acct_list"`
	// 合作银行账户，合作银行账户
	BankAccount *string `json:"bank_account,omitempty"`
	// 商户号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 系统用户编号，系统用户编号。用户注册成功后系统返回的用户编号。
	OIDUserno string `json:"oid_userno"`
	// 交易返回码，交易返回码
	RetCode string `json:"ret_code"`
	// 交易返回描述，交易返回描述
	RetMsg string `json:"ret_msg"`
	// 商户用户唯一编号，用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户
	UserID string `json:"user_id"`
	// 用户名称，用户名称
	//UserName string `json:"user_name"`
}

type AcctList struct {
	// 账户状态
	AcctState string `json:"acct_state"`
	// 账户类型。见账户类型列表
	AcctType string `json:"acct_type"`
	// 可用余额，单位：元
	AmtBalaval string `json:"amt_balaval"`
	// 资金余额，单位：元
	AmtBalcur string `json:"amt_balcur"`
	// 冻结金额，单位：元
	AmtBalfrz string `json:"amt_balfrz"`
	// 昨日可用余额，单位：元
	AmtLastaval string `json:"amt_lastaval"`
	// 昨日资金余额，单位：元
	AmtLastbal string `json:"amt_lastbal"`
	// 昨日冻结金额，单位：元
	AmtLastfrz string `json:"amt_lastfrz"`
	// 账户号
	OIDAcctno string `json:"oid_acctno"`
}

// 账户状态
//type AcctState string
//
//const (
//	Cancel AcctState = "CANCEL"
//	Lock   AcctState = "LOCK"
//	Loss   AcctState = "LOSS"
//	Normal AcctState = "NORMAL"
//)

func QueryAccountInfo(env, oidPartner string, data *QueryAccountInfoRequest) (*QueryAccountInfoResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/query-acctinfo")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", oidPartner, "", jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("查询账户信息Response:", result)
	var red QueryAccountInfoResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
