package lianlianutils

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"time"
)

type ReqRegPhoneVerifyCode struct {
	Timestamp  string `json:"timestamp"`
	OidPartner string `json:"oid_partner"`
	UserId     string `json:"user_id"`
	VerifyCode string `json:"verify_code"`
	RegPhone   string `json:"reg_phone"`
	Token      string `json:"token"`
}

type RedRegPhoneVerifyCode struct {
	RetCode    string `json:"ret_code"`
	RetMsg     string `json:"ret_msg"`
	OidPartner string `json:"oid_partner"`
	UserId     string `json:"user_id"`
	RegPhone   string `json:"reg_phone"`
}

// RegPhoneVerifyCodeVerify 函数用于验证手机验证码是否正确。
//
// 参数：
//
//	env: 字符串类型，表示环境变量，用于确定请求发送到的服务器环境。
//	oidPartner: 字符串类型，合作商ID，用于标识请求的来源合作商。
//	userId: 字符串类型，用户ID，用于标识请求关联的用户。
//	verifyCode: 字符串类型，用户输入的手机验证码。
//	regPhone: 字符串类型，用户注册时使用的手机号码。
//	token: 字符串类型，用户登录或注册时获取的验证令牌。
//
// 返回值：
//
//	如果验证成功，返回一个指向RedRegPhoneVerifyCode结构体的指针和一个nil错误。
//	如果验证失败或发生其他错误，返回一个nil指针和一个包含错误信息的error对象。
//
// 说明：
//
//	该函数首先根据环境和路径获取API的URL，然后构建包含请求参数的结构体ReqRegPhoneVerifyCode。
//	接着，将请求参数序列化为JSON格式，并设置请求头。
//	通过SendPOSTRequest函数发送POST请求到指定的URL，并接收响应数据。
//	如果请求成功，将响应数据反序列化为RedRegPhoneVerifyCode结构体，并返回其指针；
//	如果请求失败、响应数据反序列化失败或验证码验证不通过，则返回相应的错误信息。
func RegPhoneVerifyCodeVerify(env, oidPartner, userId, verifyCode, regPhone, token string) (*RedRegPhoneVerifyCode, error) {
	url := GetApiUrl(env, "v2/acctmgr/regphone-verifycode-verify")
	data := ReqRegPhoneVerifyCode{
		Timestamp:  utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		OidPartner: oidPartner,
		UserId:     userId,
		VerifyCode: verifyCode,
		RegPhone:   regPhone,
		Token:      token,
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("序列化请求数据失败: %v", err.Error())
	}
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return nil, fmt.Errorf("申请手机验证码请求失败: %v", err.Error())
	}
	var red RedRegPhoneVerifyCode
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
