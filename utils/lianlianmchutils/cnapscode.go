package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

// 查询大额行号结构体
type ReqQueryCnapscode struct {
	PrcptcdId   string `json:"prcptcdId,omitempty"`
	BankCode    string `json:"bankCode"`   //银行编码
	BrabankName string `json:"branchName"` //开户支行名称
	CityCode    string `json:"cityCode"`   //城市编码
	Limit       int    `json:"limit,omitempty"`
}

type RedQueryCnapscode struct {
	Count int    `json:"count"`
	Code  string `json:"code"`
	Msg   string `json:"msg"`
	Data  []Card `json:"data"`
}

type Card struct {
	PrcptcdId  string `json:"prcptcdId"`
	BankCode   string `json:"bankCode"`
	BranchName string `json:"branchName"`
	CityCode   string `json:"cityCode"`
}

// QueryCnapscode 查询大额行号
//
// 参数:
//
//	env: string - 环境标识，用于确定访问的服务地址
//	oidPartner: string - 合作伙伴的唯一标识
//	bankCode: string - 银行代码
//	brabankName: string - 分行名称
//	cityCode: string - 城市代码
//
// 返回值:
//
//	*RedQueryCnapscode: 指向RedQueryCnapscode结构体的指针，包含查询结果
//	error: 如果发生错误，则返回错误信息
func QueryCnapscode(env, oidPartner, spNo, bankCode, brabankName, cityCode string) (*RedQueryCnapscode, error) {
	url := "https://openapi.lianlianpay.com/query/mch/v1/comp/bank/prcptcd-search"
	if env == LianEnvTest {
		url = "https://test.lianlianpay-inc.com/mpay-query-openapi/mch/v1/comp/bank/prcptcd-search"
	}
	data := ReqQueryCnapscode{
		BankCode:    bankCode,
		BrabankName: brabankName,
		CityCode:    cityCode,
	}
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	fmt.Println("请求:", string(jsonData))
	headers := GetOpenApiHeaders(env, "", oidPartner, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return nil, fmt.Errorf("查询大额行号失败: %v", err.Error())
	}
	fmt.Println("响应:", string(responseData))
	var red RedQueryCnapscode
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
