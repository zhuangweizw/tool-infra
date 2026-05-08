package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type CreatePayRequest struct {
	// 余额支付信息详情
	BalanceInfo *BalanceInfo `json:"balance_info,omitempty"`
	// 业务类型
	// 100001    虚拟商品购买
	// 100002    实物商品租购
	// 100099    其他商家消费
	BusiType string `json:"busi_type"`
	// 设备信息详情
	DeviceInfo *DeviceInfo `json:"device_info,omitempty"`
	// 扩展信息，说明：微信公众号，微信小程序，微信APP，支付宝应用，数字人民币支付时需传额外扩展参数。
	// 如需对接数币子钱包功能，需另申请数币接口文档。
	// 扩展信息中微信、支付宝、数字人民币信息选其一填写，对象格式参考示例如下：
	// forbidden_card_type：非必传，传no_credit则禁用贷记卡，不传则不禁用。
	// {
	// "wx_data": {
	// "wx_sub_mchid": "微信子商户号",
	// "appid": "微信appid",
	// "openid": "微信用户标识",
	// "forbidden_card_type": "no_credit"
	// },
	// "alipay_data": {
	// "ali_sub_mchid": "支付宝子商户号",
	// "appid": "支付宝appid",
	// "openid": "支付宝用户标识",
	// "forbidden_card_type": "no_credit"
	// },
	// "dc_data": {
	// "client_ip": "终端用户ip",
	// "qr_code": "数字人民币-主扫必填 ",
	// "trade_adrss": "交易地点(不超过24个字符)",
	// "biz_type": "业务类型（见 业务类型编码和业务种类编码说明）",
	// "category_code": "种类编码",
	// "client_no": "受理终端编号(不超过24个字符)",
	// "creditor_wallet_id": "收款方钱包id",
	// //需要数币子钱包推送的场景
	// "scene_id":"数币子钱包推送必填-场景id",
	// "phone":"数币子钱包推送必填-用户手机号",
	// "account_id":"数币子钱包推送必填-用户账号",
	// "verify_code":"数币子钱包推送必填-用户授权码"
	//
	//
	// }
	// }
	ExtendInfo string `json:"extend_info,omitempty"`
	// 商品信息详情
	GoodsInfo []GoodsInfo `json:"goods_info"`
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 支付结果通知地址，支付结果通知地址
	NotifyURL string `json:"notify_url"`
	// 订单金额，该笔订单除去余额和优惠券的资金总额，单位为RMB-元。
	// 大于0的数字，精确到小数点后两位。
	// 如：49.65
	OrderAmount string `json:"order_amount"`
	// 订单描述
	OrderInfo string `json:"order_info,omitempty"`
	// 订单有效时间，分钟为单位。
	PayExpire int64 `json:"pay_expire,omitempty"`
	// 支付方式信息详情
	PayMethodInfos []PayMethodInfo `json:"pay_method_infos"`
	// 支付方式
	PayType string `json:"pay_type,omitempty"`
	// 收款方信息
	PayeeInfos []CreatePayeeInfo `json:"payee_infos,omitempty"`
	// 风控信息详情
	RiskInfo RiskInfo `json:"risk_info"`
	//
	// 风控参数，要求上传的风控参数信息。JSON类型，具体上传内容可询问技术支持。参考文档：https://open.lianlianpay.com/docs/multipayment/accp-risk-item-overview.html
	RiskItem string `json:"risk_item"`
	// 担保交易标记，默认false。
	SecuredFlag bool `json:"secured_flag,omitempty"`
	// 门店信息详情
	StoreInfo *StoreInfo `json:"store_info,omitempty"`
	// 子商户编号
	SubMchid string `json:"sub_mchid,omitempty"`
	// 商户支付订单号，商户系统唯一订单号
	TxnSeqno string `json:"txn_seqno"`
	// 商户支付订单时间，格式：YYYYMMDDH24MISS  14位数字，精确到秒
	TxnTime string `json:"txn_time"`
	// 用户唯一编号，用户编号
	UserID string `json:"user_id"`
}

// 余额支付信息详情
type BalanceInfo struct {
	// 支付密码，余额支付默认需要支付密码
	Password *string `json:"password,omitempty"`
	// 密码随机因子key，密码随机因子key，随机因子获取接口返回
	RandomKey *string `json:"random_key,omitempty"`
	// 余额支付userid，用户在商户系统中的唯一编号，需要包装mch_id+user_id唯一
	UserID *string `json:"user_id,omitempty"`
	// 用户类型，MCH: 商户 USER: 用户
	UserType *string `json:"user_type,omitempty"`
}

// 设备信息详情
type DeviceInfo struct {
	// 设备GPS
	DeviceGps *string `json:"device_gps,omitempty"`
	// 设备ICCID
	DeviceIccid *string `json:"device_iccid,omitempty"`
	// 设备标识码
	DeviceID string `json:"device_id"`
	// 设备IMEI
	DeviceImei *string `json:"device_imei,omitempty"`
	// 设备IMSI
	DeviceImsi *string `json:"device_imsi,omitempty"`
	// 设备IP
	DeviceIP *string `json:"device_ip,omitempty"`
	// 设备MAC
	DeviceMAC *string `json:"device_mac,omitempty"`
	// 设备类型
	DeviceType *string `json:"device_type,omitempty"`
	// 设备WIFIMAC
	DeviceWifimac *string `json:"device_wifimac,omitempty"`
}

type GoodsInfo struct {
	// 商品描述
	GoodsBody *string `json:"goods_body,omitempty"`
	// 商品类目
	GoodsCategory *string `json:"goods_category,omitempty"`
	// 商品编码
	GoodsID string `json:"goods_id"`
	// 商品名称
	GoodsName *string `json:"goods_name,omitempty"`
	// 商品单价
	GoodsPrice *string `json:"goods_price,omitempty"`
	// 商品数量
	GoodsQuantity *string `json:"goods_quantity,omitempty"`
}

type PayMethodInfo struct {
	// 支付金额
	Amount string `json:"amount"`
	// 支付方式，WECHAT_APP    微信APP
	// WECHAT_JSAPI    微信公众号
	// WECHAT_NATIVE    微信扫码
	// WECHAT_APPLET    微信小程序
	// ALIPAY_NATIVE    支付宝扫码
	// ALIPAY_APP    支付宝APP
	// ALIPAY_APPLET    支付宝应用（小程序、生活号）
	// DC_NATIVE    数字人民币扫码
	// DC_APP    数字人民币APP
	// POS_NATIVE    POS收款
	// AGGREGATE_CODE    聚合码扫码
	// STATIC_CODE    静态码
	// B2C_EBANK    个人网银
	// B2B_EBANK    企业网银
	// CLOUDPAY_APP    云闪付APP
	// QUICK_PAY    快捷支付
	// WECHAT_BUSI_H5    微企付H5
	// WECHAT_BUSI_PC    微企付PC
	// WECHAT_BUSI_APP    微企付APP
	// WECHAT_BUSI_APPLET    微企付小程序
	// WECHAT_BUSI_NATIVE    微企付扫码
	PayType string `json:"pay_type"`
}

type CreatePayeeInfo struct {
	// 收款方账户类型，用户账户：USEROWN
	// 平台商户自有资金账户：MCHOWN
	// 平台商户优惠券账户：MCHCOUPON
	// 平台商户手续费账户：MCHFEE
	// 平台商户担保账户：MCHASSURE
	PayeeAccttype string `json:"payee_accttype"`
	// 收款方金额，单位元，精确到小数点后两位
	PayeeAmount string `json:"payee_amount"`
	// 收款方备注
	PayeeMemo *string `json:"payee_memo,omitempty"`
	// 收款方类型，商户：MCH
	// 用户：USER
	PayeeType string `json:"payee_type"`
	// 收款方用户id，当收款方类型是商户时，填平台商户号
	PayeeUid *string `json:"payee_uid,omitempty"`
}

// 风控信息详情
type RiskInfo struct {
	// 交易地址
	IPAddr string `json:"ip_addr,omitempty"`
}

// 基础类风控参数
type BaseRiskItemParams struct {
	//基础类风控参数
	FrmsWareCategory     string `json:"frms_ware_category" description:"商品类目。详见商品类目表。"`
	UserInfoMerchtUserno string `json:"user_info_mercht_userno" description:"商户用户唯一标识。商户系统中对用户的唯一编号，可与支付请求时的user_id相同。"`
	UserInfoBindPhone    string `json:"user_info_bind_phone" description:"用户绑定手机号。如商户确实没有收集的，需要与连连技术支持特殊说明。（接入微信支付的商户，若未强制绑定手机号，在商户无法获取用户手机号的情况下，该参数可不传）"`
	UserInfoDtRegister   string `json:"user_info_dt_register" description:"注册时间。用户在商户系统中的注册时间，格式须为yyyyMMddHHmmss，24小时制。"`
	GoodsName            string `json:"goods_name" description:"商品名称。"`
	//API调用必传参数
	FrmsClientChnl string `json:"frms_client_chnl" description:"业务来源。0 - 商户代扣模式，10 - APP，13 - PC，16 - H5，18 - IVR。"`
	FrmsIpAddr     string `json:"frms_ip_addr" description:"用户交易请求IP，frms_client_chnl=0可不传。"`
	UserAuthFlag   string `json:"user_auth_flag" description:"用户授权标记。0 - 否，1 - 是。该字段指开通API的商户，用户有无勾选连连支付服务协议。（商户接入微信扫码支付时，该字段无需传输）"`
	RepayAuthFlag  string `json:"repay_auth_flag,omitempty" description:"代收授权标记。0：否，1：是。协议代扣场景必传，该字段指开通代扣功能的商户，用户是否有授权商户委托第三方支付扣款，且协议在有效期内。"`
}

// 实物类风控参数
type ProductRiskItemParams struct {
	//基础类风控参数
	FrmsWareCategory     string `json:"frms_ware_category" description:"商品类目。详见商品类目表。"`
	UserInfoMerchtUserno string `json:"user_info_mercht_userno" description:"商户用户唯一标识。商户系统中对用户的唯一编号，可与支付请求时的user_id相同。"`
	UserInfoBindPhone    string `json:"user_info_bind_phone" description:"用户绑定手机号。如商户确实没有收集的，需要与连连技术支持特殊说明。（接入微信支付的商户，若未强制绑定手机号，在商户无法获取用户手机号的情况下，该参数可不传）"`
	UserInfoDtRegister   string `json:"user_info_dt_register" description:"注册时间。用户在商户系统中的注册时间，格式须为yyyyMMddHHmmss，24小时制。"`
	GoodsName            string `json:"goods_name" description:"商品名称。"`
	//API调用必传参数
	FrmsClientChnl string `json:"frms_client_chnl" description:"业务来源。0 - 商户代扣模式，10 - APP，13 - PC，16 - H5，18 - IVR。"`
	FrmsIpAddr     string `json:"frms_ip_addr" description:"用户交易请求IP，frms_client_chnl=0可不传。"`
	UserAuthFlag   string `json:"user_auth_flag" description:"用户授权标记。0 - 否，1 - 是。该字段指开通API的商户，用户有无勾选连连支付服务协议。（商户接入微信扫码支付时，该字段无需传输）"`
	RepayAuthFlag  string `json:"repay_auth_flag,omitempty" description:"代收授权标记。0：否，1：是。协议代扣场景必传，该字段指开通代扣功能的商户，用户是否有授权商户委托第三方支付扣款，且协议在有效期内。"`
	//实物类风控参数
	VirtualGoodsStatus   string `json:"virtual_goods_status" description:"是否含有虚拟物品。0 - 无。1 - 有。"`
	VirtualGoodsAmount   string `json:"virtual_goods_amount,omitempty" description:"虚拟物品的金额。厘为单位，100元为：100000。"`
	GoodsCount           string `json:"goods_count" description:"商品数量。"`
	DeliveryFullName     string `json:"delivery_full_name" description:"收货人姓名。"`
	DeliveryPhone        string `json:"delivery_phone" description:"收货人联系方式。"`
	LogisticsMode        string `json:"logistics_mode,omitempty" description:"物流方式。1 - 邮局平邮。2 - 普通快递。3 - 特快专递。4 - 物流货运公司。5 - 物流配送公司。6 - 国际快递。7 - 航运快递。8 - 海运。9 - 自提。"`
	DeliveryCycle        string `json:"delivery_cycle,omitempty" description:"发货时间。12h - 12小时以内。24h - 24小时以内。48h - 48小时以内。72h - 72小时以内。other - 72小时以后。"`
	DeliveryAddrProvince string `json:"delivery_addr_province" description:"收货地址省级编码，具体可参考省市编码表。"`
	DeliveryAddrCity     string `json:"delivery_addr_city" description:"收货地址市级编码，具体可参考省市编码表。"`
	DeliveryAddrFull     string `json:"delivery_addr_full,omitempty" description:"收货地址全名。"`
	DeliveryAddrDistrict string `json:"delivery_addr_district,omitempty" description:"收货地址县级编码，具体可参考省市编码表。"`
	DeliveryAddrStreet   string `json:"delivery_addr_street,omitempty" description:"收货地址县/区以下级别的地址。"`
	DeliveryMail         string `json:"delivery_mail,omitempty" description:"收货人邮箱。"`
}

// 门店信息详情
type StoreInfo struct {
	AreaCode  *string `json:"area_code,omitempty"`
	CashierNo *string `json:"cashier_no,omitempty"`
	StoreAddr *string `json:"store_addr,omitempty"`
	StoreID   string  `json:"store_id"`
	StoreName *string `json:"store_name,omitempty"`
}

type CreatePayResponse struct {
	// 商户编号，商户编号是商户在平台上开设的商户号码，为18位数字，如：201304121000001004
	MchID string `json:"mch_id"`
	// 订单金额，该笔订单的资金总额，单位为RMB-元。 大于0的数字，精确到小数点后两位。 如：49.65
	OrderAmount string `json:"order_amount"`
	// 支付信息，js支付信息、二维码信息
	Payload string `json:"payload"`
	// 平台支付订单号，连连订单唯一编号：如2011030900001098
	PlatformTxno string `json:"platform_txno"`
	// 交易结果代码，0000 见返回码8888 短信已下发，需要继续进行二次短信验证才能继续交易
	RetCode string `json:"ret_code"`
	// 交易结果描述，交易成功
	RetMsg string `json:"ret_msg"`
	// 二次验证token，当存在余额支付时，如果开启余额短信验证时，改字段必返回。当改字段返回时，需要调用5.10.3 二次短信验证接口继续交易。
	Token string `json:"token"`
	// 商户支付订单号，商户系统唯一订单号
	TxnSeqno string `json:"txn_seqno"`
}

// 创单
func CreatePayBill(env, platformId, mchId, spNo string, data *CreatePayRequest) (*CreatePayResponse, error) {
	url := "https://openapi.lianlianpay.com/mch/v1/ipay/createpay"
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("连连创单Response:", result)
	var red CreatePayResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
