package lianlianutils

import (
	"encoding/json"
	"fmt"
	"github.com/sirupsen/logrus"
)

type SecuredCancelRequest struct {
	Timestamp  string `json:"timestamp"`
	OidPartner string `json:"oid_partner"`
	//TxnSeqno   string `json:"txn_seqno"` //商户担保确认单号。传担保确认接口传的confirm_seqno的值，与accp_txno二选一，建议优先使用ACCP系统交易单号。
	AccpTxno   string `json:"accp_txno"` //ACCP系统交易单号。传担保确认接口返回的accp_confirm_txno，与txn_seqno二选一，建议优先使用ACCP系统交易单号。
}

type CancelPayeeInfo struct {
	PayeeType    string  `json:"payee_type"` //收款方类型。
	PayeeId      string  `json:"payee_id"` //收款方标识。用户的user_id或者平台商户商户号。
	Amount       string `json:"amount"` //收款金额。单位为元，精确到小数点后两位。
	AcceptAmount string `json:"accept_amount"` //已确认金额。单位为元，精确到小数点后两位。
	RefundAmount string `json:"refund_amount"` //已退金额，单位为元，精确到小数点后两位。 已撤销金额=收款金额-已确认金额-已退款金额
}

type SecuredCancelResponse struct {
	RetCode     string           `json:"ret_code"`
	RetMsg      string           `json:"ret_msg"`
	OidPartner  string           `json:"oid_partner"`
	AccpTxno    string           `json:"accp_txno"`
	TxnSeqno    string           `json:"txn_seqno"`
	TotalAmount string          `json:"total_amount"` //订单总金额，单位为元，精确到小数点后两位
	PayeeInfo   []*CancelPayeeInfo `json:"payee_info"`
}

// 担保确认撤销
func SecuredCancel(env string, data *SecuredCancelRequest) (*SecuredCancelResponse, error) {
	url := GetApiUrl(env, "/v1/txn/cancel-secured-payment")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		logrus.Errorln("担保确认撤销err:", err.Error())
		return nil, err
	}
	result := string(responseData)
	fmt.Println("担保确认撤销Response:", result)
	logrus.Warningln("担保确认撤销Response:", result)
	var red SecuredCancelResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		logrus.Errorln("担保确认撤销反序列化响应数据失败:", err.Error())
		return nil, err
	}
	return &red, nil
}
