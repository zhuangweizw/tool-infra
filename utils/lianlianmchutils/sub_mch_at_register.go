package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type SubMchRegisterRequest struct {
	// 必传基础参数
	MchID        string `json:"mch_id"`         // 商户编号，18位数字
	UserID       string `json:"user_id"`        // 用户唯一编号，40字符
	TxnSeqno     string `json:"txn_seqno"`      // 交易流水号，32字符
	ChnlNo       string `json:"chnl_no"`        // 渠道商号
	ChnlType     string `json:"chnl_type"`      // 渠道类型：WECHAT/ALIPAY
	ChnlName     string `json:"chnl_name"`      // 渠道商户名称
	ContactPhone string `json:"contact_phone"`  // 联系人手机号
	ContactEmail string `json:"contact_email"`  // 联系人邮箱
	ServicePhone string `json:"service_phone"`  // 客服电话
	MchShortName string `json:"mch_short_name"` // 商户简称

	// 地址信息
	Province string `json:"province"` // 省编码，如110000（北京市）
	City     string `json:"city"`     // 市编码，如110100（市辖区）
	Area     string `json:"area"`     // 区编码，如110101（东城区）
	Address  string `json:"address"`  // 详细地址

	// 可选微信信息
	WechatInfo *WechatInfo `json:"wechat_info,omitempty"` // 微信配置
}

// 微信子信息结构体
type WechatInfo struct {
	// 组织类型（枚举值见下方注释）
	OrgType string `json:"org_type,omitempty"`
	// 场景标识（枚举值：W1/W2/W3/W4/W5/W6）
	SceneFlag string `json:"scene_flag,omitempty"`
	// 是否金融机构
	FinancialFlag bool `json:"financial_flag,omitempty"`
	// 是否保险行业
	InsuranceFlag bool `json:"insurance_flag,omitempty"`
}

// 交易响应结构体
type SubMchRegisterResponse struct {
	// 交易结果代码，必填，长度4
	RetCode string `json:"ret_code" validate:"required,len=4"`
	// 交易结果描述，必填，长度<=100
	RetMsg string `json:"ret_msg" validate:"required,max=100"`
	// 渠道类型
	ChnlType string `json:"chnl_type"`
	// 子商户编号，服务商模式可能返回，长度18
	SubMchid *string `json:"sub_mchid" validate:"omitempty,len=18"`
}

// 二级商户AT报备
func SubMchTransactionAtRegister(env, platFormId, mchId, spNo string, data *SubMchRegisterRequest) (*SubMchRegisterResponse, error) {
	url := GetApiUrl(env, "/sp/v1/customer/access/subMchAtRegister")
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platFormId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("二级商户AT报备Response:", result)
	var red SubMchRegisterResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
