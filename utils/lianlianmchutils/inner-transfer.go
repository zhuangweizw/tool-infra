package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

// 内部代发申请
type InnerTransferRequest struct {
	Timestamp          string              `json:"timestamp"` //时间戳
	MchId              string              `json:"mch_id"`
	SubMchId           string              `json:"sub_mchid"`
	NotifyURL          string              `json:"notify_url"`          //交易结果异步通知接收地址，建议HTTPS协议。
	FundsFlag          string              `json:"funds_flag"`          //垫资标识
	DirectionalpayFlag string              `json:"directionalpay_flag"` //定向支付标识
	ContinuouslyFlag   string              `json:"continuously_flag"`   //连续代发标识。
	OrderInfo          string              `json:"order_info"`
	PayerInfo          TransferPayerInfo   `json:"payer_info"`
	PayeeInfo          []TransferPayeeInfo `json:"payee_info"`
	RiskInfo           string              `json:"risk_info"`
	TxnSeqno           string              `json:"txn_seqno"`
	TxnTime            string              `json:"txn_time"`
	TxnPurpose         string              `json:"txn_purpose"`
	OrderAmount        string              `json:"order_amount"`
	//RiskItem           string              `json:"risk_item"` //风险控制参数
}

type TransferPayerInfo struct {
	PayerType     string `json:"payer_type"`               //收款方类型。 1：个人 2：企业
	PayerId       string `json:"payer_id"`                 //收款方ID
	PayerAcctType string `json:"payer_accttype,omitempty"` //收款方账户类型
	Password      string `json:"password,omitempty"`       //支付密码。
	RandomKey     string `json:"random_key,omitempty"`     //密码因子
	PapAgreeNo    string `json:"pap_agree_no,omitempty"`   //协议号
}

type TransferPayeeInfo struct {
	PayeeType     string `json:"payee_type"`     //收款方类型。 1：个人 2：企业
	PayeeId       string `json:"payee_id"`       //收款方ID
	PayeeAcctType string `json:"payee_accttype"` //收款方账户类型
	PayeeAmount   string `json:"payee_amount"`   //收款金额。单位：元，精确到小数点后两位。
}

type InnerTransferResponse struct {
	RetCode      string               `json:"ret_code"`
	RetMsg       string               `json:"ret_msg"`
	MchID        string               `json:"mch_id"`
	SubMchid     string               `json:"sub_mchid"`
	UserID       string               `json:"user_id"`
	TxnSeqno     string               `json:"txn_seqno"`
	OrderAmount  int                  `json:"order_amount"`
	AccountDate  string               `json:"account_date"`
	PlatformTxno TransferPlatformTxno `json:"platform_txno"`
	Token        string               `json:"token"`
}

type TransferPlatformTxno struct {
	PlatformTxno string `json:"platform_txno"`
}

func InnerTransferMoney(env string, platformId, mchId, spNo string, data InnerTransferRequest) (*InnerTransferResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/txn/inner-transfer")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("代发Response:", result)
	var red InnerTransferResponse
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
