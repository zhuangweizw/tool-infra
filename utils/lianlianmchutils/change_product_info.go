package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type ChangeProductInfoRequest struct {
	// 商户号
	MchID string `json:"mch_id"`
	// 异步通知地址
	NotifyURL string `json:"notify_url"`
	// 产品信息，产品信息
	ProductInfos []ProductInfoF `json:"product_infos,omitempty"`
	// 协议信息，协议信息
	ProtocolInfo *ProtocolInfoF `json:"protocol_info,omitempty"`
	// 经营场景信息，目前只支持全量修改（全量修改包括新增或编辑经营场景）
	SalesInfos *SalesInfosF `json:"sales_infos,omitempty"`
	// 结算信息，结算信息 只支持修改不支持新增多个结算卡
	SettleInfo *SettleInfoF `json:"settle_info,omitempty"`
	// 请求单号
	TxnSeqno string `json:"txn_seqno"`
	// 收单商户标识
	UserID string `json:"user_id"`
}

type ProductInfoF struct {
	// 支付宝相关信息
	AlipayInfo *AlipayInfo `json:"alipay_info,omitempty"`
	// 计费信息
	ChargeInfos []ChargeInfo `json:"charge_infos,omitempty"`
	// 操作类型，ADD:新增 | MODIFY:修改
	OperatorType OperatorType `json:"operator_type"`
	// 支付方式，支付方式，支持传多个，以英文逗号分隔
	PayType string `json:"pay_type"`
	// 产品编码
	ProductCode string `json:"product_code"`
	// 保留域，认证支付必填
	Reserved *Reserved `json:"reserved,omitempty"`
	// 微信支付宝相关产品信息
	WxInfo *WxInfo `json:"wx_info,omitempty"`
}

// 保留域，认证支付必填
type Reserved struct {
	// 单位时间扣款次数
	Frequency string `json:"frequency"`
	// 单笔扣款最大金额
	MaxAmt string `json:"max_amt"`
	// 用途
	Remark string `json:"remark"`
	// 时间单位
	TimeUnit string `json:"time_unit"`
	// 有效期
	ValidMonth string `json:"valid_month"`
}

// 经营场景信息，目前只支持全量修改（全量修改包括新增或编辑经营场景）
type SalesInfosF struct {
	// app应用场景
	AppInfo []AppInfo `json:"app_info,omitempty"`
	// 线下场景
	OfflineInfo []OfflineInfo `json:"offline_info,omitempty"`
	// 互联网场景，互联网场景
	WebInfo []WebInfo `json:"web_info,omitempty"`
}

// // 结算信息，结算信息 只支持修改不支持新增多个结算卡
type SettleInfoF struct {
	// 结算卡信息
	BankCardInfo BankCardInfo `json:"bank_card_info"`
	// 结算材料
	SettleMaterials SettleMaterials `json:"settle_materials"`
}

// 支付方式
type PayType string

const (
	AggregateCode PayType = "AGGREGATE_CODE"
	AlipayApplet  PayType = "ALIPAY_APPLET"
	AlipayNative  PayType = "ALIPAY_NATIVE"
	B2BEbank      PayType = "B2B_EBANK"
	B2BOrderEbank PayType = "B2B_ORDER_EBANK"
	B2CEbank      PayType = "B2C_EBANK"
	CloudpayApp   PayType = "CLOUDPAY_APP"
	DcApp         PayType = "DC_APP"
	DcNative      PayType = "DC_NATIVE"
	PosNative     PayType = "POS_NATIVE"
	StaticCode    PayType = "STATIC_CODE"
	WechatApplet  PayType = "WECHAT_APPLET"
	WechatJsapi   PayType = "WECHAT_JSAPI"
	WechatNative  PayType = "WECHAT_NATIVE"
)

// 操作类型，ADD:新增 | MODIFY:修改
type OperatorType string

const (
	Add    OperatorType = "ADD"
	Modify OperatorType = "MODIFY"
)

type ChangeProductInfoResponse struct {
	// 交易结果代码，0000 （受理成功）
	RetCode string `json:"ret_code"`
	// 交易结果描述，交易结果描述
	RetMsg string `json:"ret_msg"`
}

type ChangeMchInfoRequest struct {
	// 连连变更流水号
	PlatformTxno *string `json:"platform_txno,omitempty"`
	// 应答码
	RetCode string `json:"ret_code"`
	// 应答信息
	RetMsg string `json:"ret_msg"`
	// 变更状态，SUCCESS:成功，FAIL:失败
	Status string `json:"status"`
	// 外部请求单号
	TxnSeqno *string `json:"txn_seqno,omitempty"`
}

// 二级商户产品业务信息修改
func SubMchProductInfo(env, platformId, mchId, spNo string, data ChangeProductInfoRequest) (*ChangeProductInfoResponse, error) {
	url := "https://openapi.lianlianpay.com/sp/v1/customer/modify/productInfo"
	if env == "test" {
		url = "https://openapi-test2.lianlianpay-inc.com/sp/v1/customer/modify/productInfo"
	}
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("二级商户产品业务信息修改Response:", result)
	var red ChangeProductInfoResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
