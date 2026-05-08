package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

// 支付请求主结构体
type SubMchConfigRequest struct {
	TxnSeqno     string        `json:"txn_seqno" validate:"required,len=32"`         // 必传，32位唯一流水号
	NotifyUrl    string        `json:"notify_url" validate:"required"`               // 必传，回调地址
	MchID        *string       `json:"mch_id,omitempty" validate:"omitempty,len=18"` // 服务商模式必传，18位商户号
	SubMchID     string        `json:"sub_mch_id" validate:"required"`               // 必传，子商户号
	WechatConfig *WechatConfig `json:"wechat_config,omitempty"`                      // 可选微信配置
}

// 微信支付子配置结构体
type WechatConfig struct {
	AppID     *string `json:"app_id,omitempty"` // 二选一，与JsapiPath互斥
	PayType   string  `json:"pay_type" validate:"required,oneof=WECHAT_APP WECHAT_JSAPI WECHAT_APPLET WECHAT_LLAPPLET WECHAT_H5 WECHAT_MICROPAY WECHAT_BUSI_APP WECHAT_BUSI_APPLET WECHAT_BUSI_H5 WECHAT_BUSI_NATIVE WECHAT_BUSI_PC WECHAT_B2B_APPLET"`
	JsapiPath *string `json:"jsapi_path,omitempty"` // 二选一，与AppID互斥
}

type SubMchConfigResponse struct {
	// 交易结果代码，必填，4位定长
	RetCode string `json:"ret_code" validate:"required,len=4"`
	// 交易结果描述，必填，最大100字符
	RetMsg string `json:"ret_msg" validate:"required,max=100"`
}

func SubMchWeixinConfig(env, platFormId, mchId, spNo string, data *SubMchConfigRequest) (*SubMchConfigResponse, error) {
	url := GetApiUrl(env, "/sp/v1/at/submchconfig")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platFormId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("二级商户微信配置Response:", result)
	var red SubMchConfigResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
