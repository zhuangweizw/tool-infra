package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type MchApplyResultQueryRequest struct {
	// 进件流水单号
	TxnSeqno string `json:"txn_seqno"`
}

type MchApplyResultQueryResponse struct {
	FailReason string `json:"fail_reason,omitempty"`
	// 成功状态返回
	FinishTime string `json:"finish_time,omitempty"`
	MchID      string  `json:"mch_id"`
	// 0000 （受理成功）
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// SUCCESS:进件成功
	Status   string `json:"status"`
	TxnSeqno string `json:"txn_seqno"`
}

// 二级商户开户结果查询
func MchApplyResultQuery(env, platFormId string, data *MchApplyResultQueryRequest) (*MchApplyResultQueryResponse, error) {
	url := "https://openapi.lianlianpay.com/sp/v1/customer/access/query"
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platFormId, "", "", jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("二级商户进件结果查询Response:", result)
	var red MchApplyResultQueryResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
