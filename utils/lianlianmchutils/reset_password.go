package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type ResetPasswordRequest struct {
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 支付密码，6-12位的字母、数字，不可以是连续或者重复的数字和字母，正则：^[a-zA-Z0-9]{6,12}$。 通过密码控件加密成密文传输。
	//"ANDROID"
	//"H5"
	//"IOS"
	//"PCH5"
	Password string `json:"password"`
	// 新支付密码，6-12位的字母、数字，不可以是连续或者重复的数字和字母，正则：^[a-zA-Z0-9]{6,12}$。完整校验代码示例 通过密码控件加密成密文传输。
	PasswordNew string `json:"password_new"`
	// 密码随机因子key，随机因子获取接口返回，或弹框控件回调函数返回。
	RandomKey string `json:"random_key"`
	// 风险控制参数，风险控制参数。连连风控部门要求商户统一传入风险控制参数字段，字段值为json 字符串的形式。传入示例及要求见风险控制说明。
	RiskItem string `json:"risk_item\t,omitempty"`
	// 子商户编号，服务商模式使用
	SubMchid string `json:"sub_mchid,omitempty"`
	UserID   string `json:"user_id"`
}

type ResetPasswordResponse struct {
	// 商户编号，商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 交易结果代码，见码表
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 子商户编号
	SubMchid string `json:"sub_mchid,omitempty"`
	// 所属用户编号
	UserID string `json:"user_id"`
}

// 修改密码
func ResetPasswordApply(env, mchId, spNo string, data *ResetPasswordRequest) (*ResetPasswordResponse, error) {
	url := GetApiUrl(env, "/v1/accp/acctmgr/change-password")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, "", mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连修改密码申请Response:", result)
	var red ResetPasswordResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
