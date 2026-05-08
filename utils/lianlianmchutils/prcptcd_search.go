package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type PrcptcdSearchRequest struct {
	// 银行编码
	BankCode *string `json:"bankCode,omitempty"`
	// 支行名称
	BranchName *string `json:"branchName,omitempty"`
	// 城市编码
	CityCode *string `json:"cityCode,omitempty"`
	// 返回记录条数
	Limit *string `json:"limit,omitempty"`
	// 大额行号
	PrcptcdID *string `json:"prcptcdId,omitempty"`
}

type PrcptcdSearchResponse struct {
	// 响应编码
	Code string `json:"code"`
	// 记录条数
	Count int64 `json:"count"`
	// 数据集
	Data []Datum `json:"data"`
	// 响应信息
	Msg string `json:"msg"`
}

type Datum struct {
	// 银行编码
	BankCode *string `json:"bankCode,omitempty"`
	// 支行名称
	BranchName *string `json:"branchName,omitempty"`
	// 城市编码
	CityCode *string `json:"cityCode,omitempty"`
	// 大额行号
	PrcptcdID *string `json:"prcptcdId,omitempty"`
}

// 企业开户申请
func PrcptcdSearch(env, platFormId, mchId, spNo string, data *PrcptcdSearchRequest) (*PrcptcdSearchResponse, error) {
	url := "https://openapi.lianlianpay.com/query/mch/v1/comp/bank/prcptcd-search"
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platFormId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("大额行号查询Response:", result)
	var red PrcptcdSearchResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
