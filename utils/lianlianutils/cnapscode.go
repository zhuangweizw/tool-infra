package lianlianutils

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"time"
)

// 查询大额行号结构体
type ReqQueryCnapscode struct {
	Timestamp   string `json:"timestamp"`
	OidPartner  string `json:"oid_partner"`
	BankCode    string `json:"bankCode"`     //银行编码
	BrabankName string `json:"brabank_name"` //开户支行名称
	CityCode    string `json:"city_code"`    //城市编码
}

type RedQueryCnapscode struct {
	RetCode  string `json:"ret_code"` // 返回码
	RetMsg   string `json:"ret_msg"`  // 返回消息
	BankCode string `json:"bank_code"`
	CardList []Card `json:"card_list"`
}
type Card struct {
	BrabankName string `json:"brabank_name"` //名称
	CnapsCode   string `json:"cnaps_code"`   //大额行号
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
func QueryCnapscode(env, oidPartner, bankCode, brabankName, cityCode string) (*RedQueryCnapscode, error) {
	url := GetApiUrl(env, "v1/acctmgr/query-cnapscode")
	data := ReqQueryCnapscode{
		Timestamp:   utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		OidPartner:  oidPartner,
		BankCode:    bankCode,
		BrabankName: brabankName,
		CityCode:    cityCode,
	}
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	fmt.Println("请求:", string(jsonData))
	headers := GetHeaders(env, jsonData)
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
