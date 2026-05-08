package lianlianutils

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"time"
)

type RegGetRandomDTO struct {
	Timestamp        string `json:"timestamp"`
	OidPartner       string `json:"oid_partner"`
	UserId           string `json:"user_id"`
	FlagChnl         string `json:"flag_chnl"`
	PkgName          string `json:"pkg_name"`
	AppName          string `json:"app_name"`
	EncryptAlgorithm string `json:"encrypt_algorithm"`
}

type RedGetRandomDTO struct {
	RetCode          string `json:"ret_code"`
	RetMsg           string `json:"ret_msg"`
	OidPartner       string `json:"oid_partner"`
	UserId           string `json:"user_id"`
	RandomKey        string `json:"random_key"`
	RandomValue      string `json:"random_value"`
	License          string `json:"license"`
	MapArr           string `json:"map_arr"`
	RsaPublicContent string `json:"rsa_public_content"`
	Sm2KeyHex        string `json:"sm2_key_hex"`
}

// GetRandom 从连连支付获取随机密码因子
//
// oidPartner: 合作商ID
// userId: 用户ID
// flagChnl: 渠道标识
// pkgName: 包名
// appName: 应用名
//
// 返回: 错误信息
func GetRandom(env, oidPartner, userId, flagChnl, pkgName, appName string) (*RedGetRandomDTO, error) {
	url := GetApiUrl(env, "v1/acctmgr/get-random")
	data := RegGetRandomDTO{
		Timestamp:        utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		OidPartner:       oidPartner,
		UserId:           userId,
		FlagChnl:         flagChnl,
		PkgName:          pkgName,
		AppName:          appName,
		EncryptAlgorithm: GetEncrypt(flagChnl),
	}
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return nil, fmt.Errorf("随机密码因子获取错误: %v", err.Error())
	}
	fmt.Println("响应:", string(responseData))
	// 输出响应内容
	red := RedGetRandomDTO{}
	err = json.Unmarshal(responseData, &red)
	if err != nil {
		return nil, fmt.Errorf("随机密码因子解析错误: %v", err.Error())
	}
	return &red, nil
}
