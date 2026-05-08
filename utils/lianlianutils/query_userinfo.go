package lianlianutils

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"time"
)

// 查询大额行号结构体
type ReqQueryUserInfo struct {
	Timestamp  string `json:"timestamp"`
	OidPartner string `json:"oid_partner"`
	UserId     string `json:"user_id"`
}

type RedQueryUserInfo struct {
	RetCode            string `json:"ret_code"` // 返回码
	RetMsg             string `json:"ret_msg"`  // 返回消息
	OidPartner         string `json:"oid_partner"`
	UserId             string `json:"user_id"`
	UserName           string `json:"user_name"`
	OidUserno          string `json:"oid_userno"`
	UserStatus         string `json:"user_status"`
	BankOpenFlag       string `json:"bank_open_flag"`
	BankAccount        string `json:"bank_account"`
	Remark             string `json:"remark"`
	AccountType        string `json:"account_type"`
	AccountLevel       string `json:"account_level"`
	OpenAccountWillUrl string `json:"open_account_will_url"`
}

// QueryUserInfo 查询用户账号信息
//
// 该函数用于向指定环境的服务端发送请求，查询指定用户的账号信息。
//
// 参数:
//
//	env: string - 环境标识，用于确定访问的服务地址
//	oidPartner: string - 合作伙伴的唯一标识
//	userId: string - 用户的唯一标识
//
// 返回值:
//
//	*RedQueryUserInfo: 指向RedQueryUserInfo结构体的指针，包含查询到的用户账号信息
//	error: 如果查询过程中发生错误，则返回错误信息
//
// 文档：https://open.lianlianpay.com/docs/accp/accpstandard/query-userinfo.html
func QueryUserInfo(env, oidPartner, userId string) (*RedQueryUserInfo, error) {
	url := GetApiUrl(env, "v1/acctmgr/query-userinfo")
	data := ReqQueryUserInfo{
		Timestamp:  utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		OidPartner: oidPartner,
		UserId:     userId,
	}
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	fmt.Println("请求:", string(jsonData))
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return nil, fmt.Errorf("查询账号信息失败: %v", err.Error())
	}
	fmt.Println("响应:", string(responseData))
	var red RedQueryUserInfo
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}

	return &red, nil
}
