package lianlianutils

import (
	"encoding/json"
	"fmt"
)

// RequestData 资金流水列表查询请求数据结构体
type QueryAcctserialRequest struct {
	Timestamp  string `json:"timestamp"`
	OidPartner string `json:"oid_partner"`
	UserID     string `json:"user_id,omitempty"`
	UserType   string `json:"user_type"`
	AcctType   string `json:"acct_type"`
	DateStart  string `json:"date_start"`
	DateEnd    string `json:"date_end"`
	FlagDC     string `json:"flag_dc,omitempty"`
	PageNo     string `json:"page_no"`
	PageSize   string `json:"page_size"`
	SortType   string `json:"sort_type,omitempty"`
}

// ResponseData 资金流水列表查询响应数据结构体
type QueryAcctserialResponse struct {
	RetCode     string        `json:"ret_code"`
	RetMsg      string        `json:"ret_msg"`
	OidPartner  string        `json:"oid_partner"`
	UserID      string        `json:"user_id"`
	PageNo      int           `json:"page_no"`
	TotalOutAmt string        `json:"total_out_amt"`
	TotalInAmt  string        `json:"total_in_amt"`
	TotalNum    int           `json:"total_num"`
	TotalPage   int           `json:"total_page"`
	AcctbalList []AcctbalItem `json:"acctbal_list"`
}

// AcctbalItem 资金流水列表项结构体
type AcctbalItem struct {
	DateAcct    string `json:"date_acct"`
	OidAcctno   string `json:"oid_acctno"`
	JnoAcct     string `json:"jno_acct"`
	AccpTxnno   string `json:"accp_txnno"`
	TxnType     string `json:"txn_type"`
	ProductCode string `json:"product_code,omitempty"`
	TxnTime     string `json:"txn_time"`
	FlagDC      string `json:"flag_dc"`
	Amt         string `json:"amt"`
	AmtBal      string `json:"amt_bal"`
	Memo        string `json:"memo,omitempty"`
	JnoCli      string `json:"jno_cli,omitempty"`
}

// 资金流水
func QueryAcctserial(env string, data QueryAcctserialRequest) (*QueryAcctserialResponse, error) {
	url := GetApiUrl(env, "/v1/acctmgr/query-acctserial")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("资金流水Response:", result)
	var red QueryAcctserialResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
