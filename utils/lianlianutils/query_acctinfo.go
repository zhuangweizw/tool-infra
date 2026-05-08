package lianlianutils

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"time"
)

// 查询大额行号结构体
type ReqQueryAcctInfo struct {
	Timestamp  string `json:"timestamp"`
	OidPartner string `json:"oid_partner"`
	UserId     string `json:"user_id"`
	UserType   string `json:"user_type"`
	DateAcct   string `json:"date_acct"`
}

type RedQueryAcctInfo struct {
	RetCode      string     `json:"ret_code"`
	RetMsg       string     `json:"ret_msg"`
	OidPartner   string     `json:"oid_partner"`
	UserID       string     `json:"user_id"`
	OidUserno    string     `json:"oid_userno"`
	BankAccount  string     `json:"bank_account"`
	AcctinfoList []Acctinfo `json:"acctinfo_list"`
}

// Acctinfo 账户信息结构体
type Acctinfo struct {
	OidAcctno   string `json:"oid_acctno"`
	AcctState   string `json:"acct_state"`
	AcctType    string `json:"acct_type"`
	AmtBalcur   string `json:"amt_balcur"`
	AmtBalaval  string `json:"amt_balaval"`
	AmtBalfrz   string `json:"amt_balfrz"`
	AmtLastbal  string `json:"amt_lastbal"`
	AmtLastaval string `json:"amt_lastaval"`
	AmtLastfrz  string `json:"amt_lastfrz"`
}

// 文档：https://open.lianlianpay.com/docs/accp/accpstandard/query-acctinfo.html
func QueryAcctInfo(env, oidPartner, userId, user_type string) (*RedQueryAcctInfo, error) {
	url := GetApiUrl(env, "v1/acctmgr/query-acctinfo")
	data := ReqQueryAcctInfo{
		Timestamp:  utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		OidPartner: oidPartner,
		UserId:     userId,
		UserType:   user_type,
	}
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	fmt.Println("请求:", string(jsonData))
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return nil, fmt.Errorf("查询账户信息失败: %v", err.Error())
	}
	fmt.Println("响应:", string(responseData))
	var red RedQueryAcctInfo
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}

	return &red, nil
}
