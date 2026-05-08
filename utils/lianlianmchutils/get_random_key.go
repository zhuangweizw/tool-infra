package lianlianmchutils

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianutils"
)

type GetRandomKeyRequest struct {
	// APP应用名, flag_chnl为H5、PCH5时，送商户一级域名（支持IP）
	AppName *string `json:"app_name,omitempty"`
	// 加密算法, 默认 RSA算法
	EncryptAlgorithm *EncryptAlgorithm `json:"encrypt_algorithm,omitempty"`
	// 应用渠道
	FlagChnl FlagChnl `json:"flag_chnl"`
	// 商户编号, 商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// APP包名, flag_chnl为H5、PCH5时，送商户一级域名（支持ip）
	PkgName *string `json:"pkg_name,omitempty"`
	// 子商户编号, 服务商模式使用
	SubMchid *string `json:"sub_mchid,omitempty"`
	UserID   string  `json:"user_id"`
}

// 加密算法, 默认 RSA算法
type EncryptAlgorithm string

const (
	RSA EncryptAlgorithm = "RSA"
	Sm2 EncryptAlgorithm = "SM2"
)

// 应用渠道
type FlagChnl string

const (
	Android FlagChnl = "ANDROID"
	H5      FlagChnl = "H5"
	Ios     FlagChnl = "IOS"
	Pch5    FlagChnl = "PCH5"
)

type GetRandomKeyResponse struct {
	// license, 交易成功且flag_chnl为ANDROID、IOS与H5时返回
	License *string `json:"license,omitempty"`
	// 映射数组, 交易成功且flag_chnl为H5时返回
	MapArr *string `json:"map_arr,omitempty"`
	// 商户编号, 商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 随机因子key
	RandomKey *string `json:"random_key,omitempty"`
	// 随机因子值
	RandomValue *string `json:"random_value,omitempty"`
	// 交易结果代码, 见码表
	RetCode string `json:"ret_code"`
	// 交易结果描述
	RetMsg string `json:"ret_msg"`
	// 连连RSA公钥, 交易成功后，使用RSA返回
	RSAPublicContent *string `json:"rsa_public_content,omitempty"`
	// sm2国密加密公钥, 交易成功后，使用国密算法返
	Sm2KeyH *string `json:"sm2_key_h,omitempty"`
	// 子商户编号
	SubMchid *string `json:"sub_mchid,omitempty"`
	// 所属用户编号
	UserID string `json:"user_id"`
}

func GetRandomKey(env, platFormId, mchId, spNo string, data *GetRandomKeyRequest) (*GetRandomKeyResponse, error) {
	url := GetApiUrl(env, "/mch/v1/accp/customer/regphone-verifycode-verify")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platFormId, mchId, spNo, jsonData)
	responseData, err := lianlianutils.SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("手机绑定验证Response:", result)
	var red GetRandomKeyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
