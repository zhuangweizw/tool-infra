package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type RegphoneApplyRequest struct {
	// 商户编号, 商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 绑定手机号, 绑定手机号。用户开户注册绑定手机号。需要RSA公钥加密
	RegPhone string `json:"reg_phone"`
	// 子商户编号, 服务商模式使用
	SubMchid string `json:"sub_mchid,omitempty"`
	// 用户在商户系统中的唯一编号, 用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户。由商户自定义。
	UserID string `json:"user_id"`
}

type RegphoneApplyResponse struct {
	// 商户编号, 商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 接收短验手机号, 请求受理成功时返回。手机号脱敏处理，举例：183****5737
	// 需要加密
	RegPhone *string `json:"reg_phone,omitempty"`
	// 交易结果代码, 见码表
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 子商户编号
	SubMchid *string `json:"sub_mchid,omitempty"`
	// 授权令牌, 请求受理成功时返回。有效期30分钟。
	Token *string `json:"token,omitempty"`
	// 所属用户编号
	UserID string `json:"user_id"`
}

// 发送验证码
func RegphoneApply(env, platFormId, mchId, spNo string, data *RegphoneApplyRequest) (*RegphoneApplyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/regphone-verifycode-apply")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platFormId, mchId, spNo, jsonData)
	jsonHeaders, _ := json.Marshal(headers)
	fmt.Println("headers:", jsonHeaders)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("\n 手机绑定申请Response:", result)
	var red RegphoneApplyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
