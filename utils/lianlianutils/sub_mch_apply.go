package lianlianutils

import (
	"encoding/json"
	"fmt"
)

type SubMchApplyRequest struct {
	// 经营信息 ----**必须**----
	BusinessInfo BusinessInfo `json:"business_info"`
	// 特许资质 ----**必须**----
	BusinessQualifications []BusinessQualification `json:"business_qualifications"`
	// 业务场景类别 ----**必须**----
	ChannelOnlineType ChannelOnlineType `json:"channel_online_type"`
	// 异步通知地址 ----**必须**----
	NotifyURL string `json:"notify_url"`
	// 外部用户号 ----**必须**----
	OutUserNo string `json:"out_user_no"`
	// 产品信息  ----**必须**----
	ProductInfos []ProductInfo `json:"product_infos"`
	// 协议信息  ----**必须**----
	ProtocolInfo ProtocolInfo `json:"protocol_info"`
	// 干系人信息  ----**必须**----
	RelatedPersonnel RelatedPersonnel `json:"related_personnel"`
	// 结算信息  ----**必须**----
	SettleInfo SettleInfo `json:"settle_info"`
	// 主体信息  ----**必须**----
	SubjectInfo SubjectInfo `json:"subject_info"`
	// 请求单号 ----**必须**----
	TxnSeqno string `json:"txn_seqno"`

	// 默认扣费配置信息
	DeductConfigInfo *DeductConfigInfo `json:"deduct_config_info,omitempty"`
	// 来账通
	LztInfo *LztInfo `json:"lzt_Info,omitempty"`
	// 经营场景信息, 平台商类型为撮合型平台时，使用平台商的
	SalesInfos *SalesInfos `json:"sales_infos,omitempty"`
}

// 经营信息
type BusinessInfo struct {
	// 经营地址信息 ----**必须**----
	AddressInfo BusinessInfoAddressInfo `json:"address_info"`
	// 经营场地性质 ----**必须**----
	BusinessClassify string `json:"business_classify"`
	// 业务描述, 商户描述自身业务场景，不超过500字 ----**必须**----
	BusinessDesc string `json:"business_desc"`
	// 办公场地规模 ----**必须**----
	BusinessScale string `json:"business_scale"`
	// 是否独家合作 ----**必须**----
	ExclusiveCooperate ExclusiveCooperate `json:"exclusive_cooperate"`
	// 预期交易金额 ----**必须**----
	ExpectTradeAmount string `json:"expect_trade_amount"`
	// 是否跨境业务 ----**必须**----
	ForeignBusiness ExclusiveCooperate `json:"foreign_business"`
	// 经营类目, 参照MCC表格 ----**必须**----
	Mcc string `json:"mcc"`
	// 商户名称 ----**必须**----
	MerchantName string `json:"merchant_name"`
	// 商户简称, 1、商户简称，可能在消费者支付凭证上展示，请规避敏感词汇  2、一般不超过20个字符 ----**必须**----
	MerchantShortName string `json:"merchant_short_name"`
	// 办公面积 ----**必须**----
	OfficeSpace string `json:"office_space"`
	// 客服电话, 1、请填写真实有效的客服电话，将在交易记录中向买家展示，提供咨询服务； 2、若服务商已预留客服电话，可不传，使用预留电话； 上传则使用上传的电话；
	// 未预留且未上传，则使用业务联系人电话 示例值：0758-XXXXX ----**必须**----
	ServicePhone string `json:"service_phone"`
}

// 经营地址信息
type BusinessInfoAddressInfo struct {
	// 详细地址, 详细地址（不用带省市区了） ----**必须**----
	Address string `json:"address"`
	// 区编码, 参考省市区字典 ----**必须**----
	Area string `json:"area"`
	// 市编码, 参考省市区字典 ----**必须**----
	City string `json:"city"`
	// 国家 ----**必须**----
	Nationality string `json:"nationality"`
	// 省编码, 参考省市区字典 ----**必须**----
	Province string `json:"province"`

	// 经纬度
	Latitude *string `json:"latitude,omitempty"`
	// 经纬度
	Longitude *string `json:"longitude,omitempty"`
}

type BusinessQualification struct {
	// 资质文件, 传上传文件的编号Id
	QualificationDoc []string `json:"qualification_doc,omitempty"`
	// 特许经营许可证名称, 特许经营许可名称
	QualificationName *string `json:"qualification_name,omitempty"`
	// 资质结束时间, 请按照示例值填写。  示例值：2019-06-06
	ValIdityEndTime *string `json:"valIdity_end_time,omitempty"`
	// 资质开始时间, 请按照示例值填写。  示例值：2019-06-06
	ValIdityStartTime *string `json:"valIdity_start_time,omitempty"`
}

// 默认扣费配置信息
type DeductConfigInfo struct {
	// 扣费账户类型, OWN_ACCOUNT：自有资金账户
	AccountType DeductConfigInfoAccountType `json:"account_type"`
	// 扣费商户类型, SELF_DEAL：自身承担 、 PLATFORM_MERCHANT：平台商户
	DeductTraderType DeductTraderType `json:"deduct_trader_type"`
	// 扣收方式,
	// IMMEDIATE_DEDUCTION：后付费-即扣、INSTANT_DEDUCTION：后付费-日结、ONLINE_DEDUCTION：后付费-线上月结、AFTER_DEDUCTION
	// ：后付费-线下月结
	DeductionAvenue DeductionAvenue `json:"deduction_avenue"`
}

// 来账通
type LztInfo struct {
	// 详细地址
	AddressInfo *AddressInfo `json:"address_Info,omitempty"`
	// 业务类型
	BusinessType string `json:"business_type"`
	// 来账通开户银行
	LztOpenBank string `json:"lzt_open_bank"`
	// 异步通知接收地址
	NotifyURL string `json:"notify_url"`
	// 开户页面返回地址
	OpenAccountURL string `json:"open_account_url"`
	// 备注
	Remake string `json:"remake"`
	// 门店Id
	StoreId string `json:"store_Id"`
	// 门店名称
	StoreName string `json:"store_name"`
	// 店铺地址
	StoreURL string `json:"store_url"`
}

// 详细地址
type AddressInfo struct {
	// 详细地址
	Address string `json:"address"`
	// 区编码
	Area string `json:"area"`
	// 市编码
	City string `json:"city"`
	// 省编码
	Province string `json:"province"`
}

type ProductInfo struct {
	// 支付宝相关信息
	AlipayInfo *AlipayInfo `json:"alipay_info,omitempty"`
	// 银行类型, 当产品为聚数来账通时必传
	BankType *BankType `json:"bank_type,omitempty"`
	// 计费信息
	ChargeInfos []ChargeInfo `json:"charge_infos"`
	// 产品独立扣费配置信息
	DeductConfig *DeductConfig `json:"deduct_config,omitempty"`
	// 支付方式, 支付方式，支持传多个，以英文逗号分隔
	// https://apifox.com/apIdoc/shared-0a70b4eb-d6a1-41b5-9dc8-8575c14ebdce/doc-5917373
	PayType string `json:"pay_type"`
	// 产品编码, https://apifox.com/apIdoc/shared-0a70b4eb-d6a1-41b5-9dc8-8575c14ebdce/doc-5917372
	ProductCode string `json:"product_code"`
	// 保留域, 快捷支付必填
	Reserved *Reserved `json:"reserved"`
	// 微信支付宝相关产品信息
	WxInfo *WxInfo `json:"wx_info,omitempty"`
}

// 支付宝相关信息
type AlipayInfo struct {
	AlipayChnlName string `json:"alipay_chnl_name"`
	// 支付宝渠道商户号, 支付宝渠道商户号
	AlipayChnlNo string `json:"alipay_chnl_no"`
}

type ChargeInfo struct {
	// 单笔固定金额, 计费策略为固定金额时必填
	Amount *string `json:"amount,omitempty"`
	// 银行编码
	BankCode *string `json:"bank_code,omitempty"`
	// 卡类型, 支持传多个，以英文逗号分隔
	CardType *CardType `json:"card_type,omitempty"`
	// 计费策略
	ChargeStrategy ChargeStrategy `json:"charge_strategy"`
	// 保底金额, 计费策略为固定费率时必填
	DownLimit *string `json:"down_limit,omitempty"`
	// 支付方式, 支付方式
	PayType *string `json:"pay_type,omitempty"`
	// 单笔百分比, 计费策略为固定费率时必填
	Rate *string `json:"rate,omitempty"`
	// 费率等级, 当产品为微信时必填
	RateLevel *RateLevel `json:"rate_level,omitempty"`
	// 封顶金额, 计费策略为固定费率时必填
	UpLimit *string `json:"up_limit,omitempty"`
}

// 产品独立扣费配置信息
type DeductConfig struct {
	// 扣费账户类型, OWN_ACCOUNT：自有资金账户
	AccountType DeductConfigInfoAccountType `json:"account_type"`
	// 扣费商户类型, SELF_DEAL：自身承担 、 PLATFORM_MERCHANT：平台商户
	DeductTraderType DeductTraderType `json:"deduct_trader_type"`
	// 扣收方式,
	// IMMEDIATE_DEDUCTION：后付费-即扣、INSTANT_DEDUCTION：后付费-日结、ONLINE_DEDUCTION：后付费-线上月结、AFTER_DEDUCTION
	// ：后付费-线下月结
	DeductionAvenue DeductionAvenue `json:"deduction_avenue"`
}

type Reserved struct {
	// 单位时间扣款次数
	Frequency *string `json:"frequency,omitempty"`
	// 单笔扣款最大金额
	MaxAmt *string `json:"max_amt"`
	// 用途
	Remark *string `json:"remark"`
	// 时间单位
	TimeUnit *string `json:"time_unit"`
	// 有效期
	ValIdMonth *string `json:"valId_month"`
}

// 微信支付宝相关产品信息
type WxInfo struct {
	// 微信商户名称
	WxChnlName string `json:"wx_chnl_name"`
	// 微信商户号
	WxChnlNo string `json:"wx_chnl_no"`
}

// 协议信息, 协议信息
type ProtocolInfo struct {
	// 授权函
	AuthorizationDoc *string `json:"authorization_doc,omitempty"`
	// 开户意愿授权类型, 开户意愿授权类型
	ConfirmMethod ConfirmMethod `json:"confirm_method"`
	// 协议文件, 1、可上传1张文件，请填写通过文件上传API预先上传文件生成好的DOCId 2、线下签约必传
	ProcotolDoc *string `json:"procotol_doc,omitempty"`
	// 签约方式, ONLINE：线上， OFFLINE：线下， NONE:无须签约 示例值：ONLINE
	SignMethod string `json:"sign_method"`
	// 签约人, - 法人/经营者 - 管理员 签约方式 = 线上 时必填 注：若 法人/经营者 同管理员，请选择 法人/经营者
	SignPerson string `json:"sign_person"`
}

// 干系人信息, 干系人信息
type RelatedPersonnel struct {
	// 管理员信息, 管理员信息
	AdminInfo AdminInfo `json:"admin_info"`
	// 联系人信息, 联系人信息
	ContactInfos []ContactInfo `json:"contact_infos"`
	// 收件人信息, 收件人信息
	ReceiveInfo ReceiveInfo `json:"receive_info"`
	// 股东信息, 股东信息
	ShareholderInfos []ShareholderInfo `json:"shareholder_infos"`
	// 实际控制人信息, 实际控制人信息
	UACInfo UACInfo `json:"uac_info"`
	// 受益人信息
	UboInfos UboInfos `json:"ubo_infos"`
}

// 管理员信息, 管理员信息
type AdminInfo struct {
	// 管理员邮箱
	AdminEmail string `json:"admin_email"`
	// 管理员名称
	AdminName string `json:"admin_name"`
	// 管理员手机号, 正则需满足 ^(\+?86-?)?1[3456789]\d{9}$|^(\+?)[0-9]{1,4}[-. ]?[0-9]{1,10}$
	AdminPhone string `json:"admin_phone"`
}

type ContactInfo struct {
	// 1、用于接受开户邮件及日常业务通知。 2、需要带@，遵循邮箱格式校验，该字段需进行加密处理，加密方法详见敏感信息加密说明。
	ContactEmail string `json:"contact_email"`
	// 联系人姓名, 1、该字段需进行加密处理，加密方法详见敏感信息加密说明。
	ContactName string `json:"contact_name"`
	// 1、11位数字。 2、用于连连测的重要管理信息及日常操作验证码。 3、该字段需进行加密处理，加密方法详见敏感信息加密说明。
	ContactPhone string `json:"contact_phone"`
	// 联系人类型, 四个联系人必填，联系人信息可以一样
	ContactType ContactType `json:"contact_type"`
}

// 收件人信息, 收件人信息
type ReceiveInfo struct {
	// 收件地址信息
	AddressInfo ReceiveInfoAddressInfo `json:"address_info"`
	// 收件人姓名, 收件人姓名
	Recipients string `json:"recipients"`
	// 收件人邮箱, 收件人邮箱
	RecipientsEmail string `json:"recipients_email"`
	// 收件人手机号, 收件人手机号
	RecipientsPhone string `json:"recipients_phone"`
}

// 收件地址信息
type ReceiveInfoAddressInfo struct {
	// 详细地址, 详细地址（不用带省市区了）
	Address string `json:"address"`
	// 区编码, 参考省市区字典
	Area string `json:"area"`
	// 市编码, 参考省市区字典
	City string `json:"city"`
	// 国家
	Nationality *string `json:"nationality,omitempty"`
	// 省编码, 参考省市区字典
	Province string `json:"province"`
}

type ShareholderInfo struct {
	IdBack            *string `json:"Id_back,omitempty"`
	IdFront           *string `json:"Id_front,omitempty"`
	IdName            *string `json:"Id_name,omitempty"`
	IdNo              *string `json:"Id_no,omitempty"`
	IdType            *string `json:"Id_type,omitempty"`
	ValIdityEndTime   *string `json:"valIdity_end_time,omitempty"`
	ValIdityStartTime *string `json:"valIdity_start_time,omitempty"`
}

// 实际控制人信息, 实际控制人信息
type UACInfo struct {
	// 地址信息
	AddressInfo UACInfoAddressInfo `json:"address_info"`
	// 证件信息, 证件信息
	IdInfo UACInfoIdInfo `json:"Id_info"`
	// 是否同法人, 是否同法人  Y 是  N 否
	IsIdentity string `json:"is_Identity"`
}

// 地址信息
type UACInfoAddressInfo struct {
	// 详细地址, 详细地址（不用带省市区了）
	Address string `json:"address"`
	// 区编码, 参考省市区字典
	Area string `json:"area"`
	// 市编码, 参考省市区字典
	City string `json:"city"`
	// 经纬度, 经纬度
	Latitude string `json:"latitude"`
	// 经纬度, 经纬度
	Longitude string `json:"longitude"`
	// 国家
	Nationality string `json:"nationality"`
	// 省编码, 参考省市区字典
	Province string `json:"province"`
}

// 证件信息, 证件信息
type UACInfoIdInfo struct {
	// 证件反面照片, 1、如为身份证，请上传人像面照片； 如为港澳台通行证，请上传人像面反面照片； 如为护照等背面为空白版面，再次上传人像面照片即可。
	// 2、可上传1张图片，通过文件上传生成的docId
	IdBack string `json:"Id_back"`
	// 证件正面照片, 1、请上传带有人像面的证件照片。 2，2、可上传1张图片，通过文件上传生成的docId
	IdFront string `json:"Id_front"`
	// 证件姓名, 1、请填写经营者/法定代表人对应证件姓名，1~64个中文字符、英文字符、符号。 2、该字段需进行加密处理，加密方法详见敏感信息加密说明。
	IdName string `json:"Id_name"`
	// 证件号码, 1，填写证件号码 该字段需进行加密处理，加密方法详见敏感信息加密说明。
	IdNo string `json:"Id_no"`
	// 证件类型, 枚举值： IdCARD：中国大陆居民-身份证 OVERSEA_PASSPORT：其他国家或地区居民-护照
	// HONGKONG_PASSPORT：中国香港居民-来往内地通行证 MACAO_PASSPORT：中国澳门居民-来往内地通行证
	// TAIWAN_PASSPORT：中国台湾居民-来往大陆通行证 示例值：IdCARD
	IdType string `json:"Id_type"`
	// 有效期结束时间, 1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValIdityEndTime string `json:"valIdity_end_time"`
	// 有效期开始时间, 1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValIdityStartTime string `json:"valIdity_start_time"`
}

// 受益人信息
type UboInfos struct {
	// 识别方式, EXEMPTION( "豁免识别"),     SIMPLE( "简化识别"),     GENERAL( "一般识别特批")
	IdentifyingMethod string `json:"Identifying_method"`
	// 证明材料
	ProveFiles []string  `json:"prove_files"`
	UboList    []UboList `json:"ubo_list"`
}

type UboList struct {
	// 地址信息
	AddressInfo *UboListAddressInfo `json:"address_info,omitempty"`
	// 证件信息
	IdInfo *UboListIdInfo `json:"Id_info,omitempty"`
	// -是否特批, 枚举：是、否
	SpecialApprove *string `json:"special_approve,omitempty"`
}

// 地址信息
type UboListAddressInfo struct {
	Address     string `json:"address"`
	Area        string `json:"area"`
	City        string `json:"city"`
	Nationality string `json:"nationality"`
	Province    string `json:"province"`
}

// 证件信息
type UboListIdInfo struct {
	IdBack            string `json:"Id_back"`
	IdFront           string `json:"Id_front"`
	IdName            string `json:"Id_name"`
	IdNo              string `json:"Id_no"`
	IdType            string `json:"Id_type"`
	ValIdityEndTime   string `json:"valIdity_end_time"`
	ValIdityStartTime string `json:"valIdity_start_time"`
}

// 经营场景信息, 平台商类型为撮合型平台时，使用平台商的
type SalesInfos struct {
	// app应用场景, app应用场景
	AppInfo []AppInfo `json:"app_info"`
	// 业务场景描述
	BusinessScenarioDesc string `json:"business_scenario_desc"`
	// 线下场景, 线下场景
	OfflineInfo []OfflineInfo `json:"offline_info"`
	// 互联网场景, 互联网场景
	WebInfo []WebInfo `json:"web_info"`
}

type AppInfo struct {
	// 应用说明, 1、提供应用的测试登陆账号 2、说明应用的使用方法，以供审核人员进行体验 2、不超过500个字
	ApplicationDesc *string `json:"application_desc,omitempty"`
	// 应用标识, 场景类型 = APP 时必填
	ApplicationIdentification *string `json:"application_Identification,omitempty"`
	// application_name, 请填写对应场景的应用名称
	ApplicationName *string `json:"application_name,omitempty"`
	// 其他附加资料, 按需上送
	OtherFiles []string `json:"other_files,omitempty"`
	// 手机端场景类型, 场景类型枚举： - APP - WAP - WECHAT(即微信公众号/小程序) - ALIPAY(即支付宝生活号/小程序) 示例值：WECHAT
	SceneType *string `json:"scene_type,omitempty"`
}

type OfflineInfo struct {
	// 经营内景照片, 1、线上场景填公司内景照 2、可上传1张图片，请填写通过图片上传API预先上传图片生成好的DOCId
	BusinessInteriorPhotos []string `json:"business_interior_photos,omitempty"`
	// 收银台照片, 填商户收银台照片 2、可上传1张图片，请填写通过图片上传API预先上传图片生成好的DOCId
	CashierPhoto []string `json:"cashier_photo,omitempty"`
	// 商户门头照片, 1、线上场景填公司门头照 2、可上传1张图片，请填写通过图片上传API预先上传图片生成好的DOCId
	DoorHeadPhoto []string `json:"door_head_photo,omitempty"`
	// 经营者与店铺门头合照, 1、个人必填 2、可上传1张图片，请填写通过图片上传API预先上传图片生成好的DOCId
	OperatorsShopPhoto []string `json:"operators_shop_photo,omitempty"`
	// 特殊文件, 按需上传
	SpecialFiles []string `json:"special_files,omitempty"`
}

type WebInfo struct {
	// 非主体备案授权书, 1、集成-非统一服务商的备案主体与申请主体不同时，必填 2、可上传1张文件，请填写通过文件上传API预先上传文件生成好的DOCId
	AuthorityDoc []string `json:"authority_doc,omitempty"`
	// 互联网网站域名, 1、集成-非统一服务商商户填写官网链接。链接需ICP备案，若备案主体与申请主体不同，请在【非主体备案授权书】上传加盖公章的网站授权函。
	// 2、集成-统一服务商商户填写商户自身页面链接，若没有商户域名，填 / 示例值：http://www.lianlianpay.com
	Domain *string `json:"domain,omitempty"`
	// 网站ICP备案号, 1、集成-非统一服务商商户必填 2、集成-统一服务商商户默认为服务商的备案许可号
	ICPLicenseNum *string `json:"icp_license_num,omitempty"`
	// ICP备案主体名称, 1、集成-非统一服务商商户必填 2、集成-统一服务商商户默认为服务商的备案主体名称
	ICPSubjectName *string `json:"icp_subject_name,omitempty"`
	// -备案类型, 枚举：主体备案、非主体备案
	ICPType *string `json:"icp_type,omitempty"`
	// 其他附加资料, 按需上送
	OtherFiles []string `json:"other_files,omitempty"`
}

// 结算信息, 结算信息
type SettleInfo struct {
	// 结算卡信息
	BankCardInfo BankCardInfo `json:"bank_card_info"`
	// 结算材料
	SettleMaterials SettleMaterials `json:"settle_materials"`
	// 结算规则
	SettleRuleConfig SettleRuleConfig `json:"settle_rule_config"`
}

// 结算卡信息
type BankCardInfo struct {
	// 账户名称, 1、账户类型 = 对公 时，账户名称同商户名称；  2、账户类型 = 对私同法人 时，账户名称须保持和法人/经营者姓名一致；  3、账户类型 = 对私非法人
	// 时，需要填写账户名称；  4、该字段需进行加密处理，加密方法详见敏感信息加密说明。
	AccountName string `json:"account_name"`
	// 银行账号, 银行账号
	AccountNumber string `json:"account_number"`
	// 卡类型, 枚举值： .    BANK_ACCOUNT_CORPORATE：对公银行账户 .    BANK_ACCOUNT_PERSONAL：经营者个人银行卡
	// 示例值：BANK_ACCOUNT_TYPE_CORPORATE
	AccountType BankCardInfoAccountType `json:"account_type"`
	// 开户银行编号, 开户银行编号
	BankCode string `json:"bank_code"`
	// 支行号
	CnapsCode string `json:"cnaps_code"`
	// 支行名
	CnapsName string `json:"cnaps_name"`
}

// 结算材料
type SettleMaterials struct {
	// 银行卡反面照, 账户类型 非对公 时必填 2、可上传1张图片，请填写通过图片上传API预先上传图片生成好的DOCId
	BankCardBack string `json:"bank_card_back"`
	// 银行卡正面照, 1、    账户类型非对公 时必填 可上传1张图片，请填写通过图片上传API预先上传图片生成好的DOCId
	BankCardFront string `json:"bank_card_front"`
	// 开户许可证照片, 1、    账户类型 = 对公 时必填 可上传1张图片，请填写通过图片上传API预先上传图片生成好的DOCId
	OpenPermit string `json:"open_permit"`
	// 其他材料, 按需填写
	OtherFile []string `json:"other_file"`
	// 结算人身份证号, 账户类型 = 对私非法人 时必填 2、该字段需进行加密处理，加密方法详见敏感信息加密说明。
	SettleIdCard string `json:"settle_Id_card"`
}

// 结算规则
type SettleRuleConfig struct {
	// 结算周期
	SettleCircle SettleCircle `json:"settle_circle"`
	// 结算初始金额
	SettleInitialAmount string `json:"settle_initial_amount"`
	// 结算方式
	SettleType SettleType `json:"settle_type"`
}

// 主体信息
type SubjectInfo struct {
	// 证照信息
	BusinessLicenseInfo BusinessLicenseInfo `json:"business_license_info"`
	// 法人/经营者信息
	IdentityInfo IdentityInfo `json:"Identity_info"`
	// 主体类型, 1、SUBJECT_TYPE_INDIVIdUAL（个体户）：营业执照上的主体类型一般为个体户、个体工商户、个体经营；
	// 2、SUBJECT_TYPE_ENTERPRISE（企业）：营业执照上的主体类型一般为有限公司、有限责任公司；
	// 3、SUBJECT_TYPE_INSTITUTIONS（党政、机关及事业单位）：包括国内各级、各类政府机构、事业单位等（如：公安、党团、司法、交通、旅游、工商税务、市政、医疗、教育、学校等机构）；
	// 4、SUBJECT_TYPE_OTHERS（其他组织）：不属于企业、政府/事业单位的组织机构（如社会团体、民办非企业、基金会），要求机构已办理组织机构代码证。
	// 5、SUBJECT_TYPE_USER：个人 示例值：SUBJECT_TYPE_ENTERPRISE
	SubjectType string `json:"subject_type"`
}

// 证照信息
type BusinessLicenseInfo struct {
	// 注册地址信息, 参考省市区字典
	AddressInfo BusinessLicenseInfoAddressInfo `json:"address_info"`
	// 核准日期, 结束时间大于开始时间。 示例值：2019-06-06
	ApprovedDate string `json:"approved_date"`
	// 经营范围, 经营范围
	BusinessScope string `json:"business_scope"`
	// 证照图片, 1、可上传1张图片，请填写通过图片上传API预先生成的doc_Id。
	LicenseImg string `json:"license_img"`
	// 证照登记名称, 1、请填写营业执照上的商户名称，1~128个字符，支持括号。 2、个体户营业执照若为“*”或者“***”则按“个体户_经营者姓名”格式填写，如“个体户_张三”
	// 示例值：连连银通电子支付有限公司
	LicenseName string `json:"license_name"`
	// 证照编号, 1、如是营业执照请填写营业执照上的营业执照注册号，注册号格式须为15位数字或18位数字|大写字母。
	// 2、如是其他证照请填写相关的证照编号，证照类型与商户签约类型匹配。 示例值：123456789012345678
	LicenseNumber string `json:"license_number"`
	// 证照类型, 1、见《商户证照类型表》
	LicenseType string `json:"license_type"`
	// 实缴资本, 单位默认为(万元)，不需要带单位
	RealPayCapital int64 `json:"real_pay_capital"`
	// 成立日期, 结束时间大于开始时间。 示例值：2019-06-06
	RegisterDate string `json:"register_date"`
	// 注册资本, 单位默认为(万元)，不需要带单位
	RegisteredCapital int64 `json:"registered_capital"`
	// 证照有效期结束时间, 1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValIdityEndTime string `json:"valIdity_end_time"`
	// 证照有效期开始时间, 1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValIdityStartTime string `json:"valIdity_start_time"`
}

// 注册地址信息, 参考省市区字典
type BusinessLicenseInfoAddressInfo struct {
	// 详细地址, 注册详细地址（不用带省市区了）
	Address string `json:"address"`
	// 区编码, 参考省市区字典
	Area string `json:"area"`
	// 市编码, 参考省市区字典
	City string `json:"city"`
	// 国家
	Nationality string `json:"nationality"`
	// 省编码, 参考省市区字典
	Province string `json:"province"`
}

// 法人/经营者信息
type IdentityInfo struct {
	// 法人地址信息
	AddressInfo IdentityInfoAddressInfo `json:"address_info"`
	// 年龄
	Age int64 `json:"age"`
	// 出生日期
	Birthday *string `json:"birthday,omitempty"`
	// 证件信息
	IdInfo IdentityInfoIdInfo `json:"Id_info"`
	// 是否法人, true：是，false：否
	IsPhone *bool `json:"is_phone"`
	// 手持证件照, 个人必填
	OperatorsIdcard string `json:"operators_Idcard"`
	// 法人/经营者手机号
	Phone string `json:"phone"`
}

// 法人地址信息
type IdentityInfoAddressInfo struct {
	// 详细地址, 详细地址（不用带省市区了）
	Address string `json:"address"`
	// 区编码, 参考省市区字典
	Area string `json:"area"`
	// 市编码, 参考省市区字典
	City string `json:"city"`
	// 经纬度
	Latitude string `json:"latitude"`
	// 经纬度
	Longitude string `json:"longitude"`
	// 国家
	Nationality string `json:"nationality"`
	// 省编码, 参考省市区字典
	Province string `json:"province"`
}

// 证件信息
type IdentityInfoIdInfo struct {
	// 证件反面照片, 1、如为身份证，请上传人像面照片； 如为港澳台通行证，请上传人像面反面照片； 如为护照等背面为空白版面，再次上传人像面照片即可。
	// 2、可上传1张图片，通过文件上传生成的docId
	IdBack string `json:"Id_back"`
	// 证件正面照片, 1、请上传带有人像面的证件照片。 2，2、可上传1张图片，通过文件上传生成的docId
	IdFront string `json:"Id_front"`
	// 证件姓名, 1、请填写经营者/法定代表人对应证件姓名，1~64个中文字符、英文字符、符号。 2、该字段需进行加密处理，加密方法详见敏感信息加密说明。
	IdName string `json:"Id_name"`
	// 证件号码, 1，填写证件号码 该字段需进行加密处理，加密方法详见敏感信息加密说明。
	IdNo string `json:"Id_no"`
	// 证件类型, 枚举值： IdCARD：中国大陆居民-身份证 OVERSEA_PASSPORT：其他国家或地区居民-护照
	// HONGKONG_PASSPORT：中国香港居民-来往内地通行证 MACAO_PASSPORT：中国澳门居民-来往内地通行证
	// TAIWAN_PASSPORT：中国台湾居民-来往大陆通行证 示例值：IdCARD
	IdType string `json:"Id_type"`
	// 有效期结束时间, 1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06，长期填写：9999-01-01
	ValIdityEndTime string `json:"valIdity_end_time"`
	// 有效期开始时间, 1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValIdityStartTime string `json:"valIdity_start_time"`
}

// 是否独家合作
//
// 是否跨境业务
type ExclusiveCooperate string

const (
	N ExclusiveCooperate = "N"
	Y ExclusiveCooperate = "Y"
)

// 业务场景类别
type ChannelOnlineType string

const (
	Offline ChannelOnlineType = "OFFLINE"
	Online  ChannelOnlineType = "ONLINE"
)

// 扣费账户类型, OWN_ACCOUNT：自有资金账户
type DeductConfigInfoAccountType string

const (
	OwnAccount DeductConfigInfoAccountType = "OWN_ACCOUNT"
)

// 扣费商户类型, SELF_DEAL：自身承担 、 PLATFORM_MERCHANT：平台商户
type DeductTraderType string

const (
	PlatformMerchant DeductTraderType = "PLATFORM_MERCHANT"
	SelfDeal         DeductTraderType = "SELF_DEAL"
)

// 扣收方式,
// IMMEDIATE_DEDUCTION：后付费-即扣、INSTANT_DEDUCTION：后付费-日结、ONLINE_DEDUCTION：后付费-线上月结、AFTER_DEDUCTION
// ：后付费-线下月结
type DeductionAvenue string

const (
	AfterDeduction     DeductionAvenue = "AFTER_DEDUCTION"
	ImmediateDeduction DeductionAvenue = "IMMEDIATE_DEDUCTION"
	InstantDeduction   DeductionAvenue = "INSTANT_DEDUCTION"
	OnlineDeduction    DeductionAvenue = "ONLINE_DEDUCTION"
)

// 银行类型, 当产品为聚数来账通时必传
type BankType string

const (
	Aibank  BankType = "aibank"
	Onebank BankType = "onebank"
	Xwbank  BankType = "xwbank"
)

// 卡类型, 支持传多个，以英文逗号分隔
type CardType string

const (
	CreditCard CardType = "CREDIT_CARD" // 信用卡
	DebitCard  CardType = "DEBIT_CARD"  // 借记卡
)

// 计费策略
type ChargeStrategy string

const (
	FixedAmount ChargeStrategy = "FIXED_AMOUNT" // 固定金额
	FixedRate   ChargeStrategy = "FIXED_RATE"   // 固定费率
)

// 费率等级, 当产品为微信时必填
type RateLevel string

const (
	W3 RateLevel = "W3"
	W6 RateLevel = "W6"
)

// 开户意愿授权类型, 开户意愿授权类型
type ConfirmMethod string

const (
	LegalPersonAuthorization ConfirmMethod = "LEGAL_PERSON_AUTHORIZATION" // 法人授权
	OpenAccountAuthorization ConfirmMethod = "OPEN_ACCOUNT_AUTHORIZATION" // 开户意愿授权
)

// 联系人类型, 四个联系人必填，联系人信息可以一样
type ContactType string

const (
	BusinessContactPerson ContactType = "BUSINESS_CONTACT_PERSON" // 法人
	FinContactPerson      ContactType = "FIN_CONTACT_PERSON"      // 财务
	RiskContactPerson     ContactType = "RISK_CONTACT_PERSON"     // 风控
	TechContactPerson     ContactType = "TECH_CONTACT_PERSON"     // 技术支持
)

// 卡类型, 枚举值： .    BANK_ACCOUNT_CORPORATE：对公银行账户 .    BANK_ACCOUNT_PERSONAL：经营者个人银行卡
// 示例值：BANK_ACCOUNT_TYPE_CORPORATE
type BankCardInfoAccountType string

const (
	BankAccountCorporate     BankCardInfoAccountType = "BANK_ACCOUNT_CORPORATE"
	BankAccountPersonalLegal BankCardInfoAccountType = "BANK_ACCOUNT_PERSONAL_LEGAL"
)

// 结算周期
type SettleCircle string

const (
	D1 SettleCircle = "D1"
	T1 SettleCircle = "T1"
)

// 结算方式
type SettleType string

const (
	AutoSettle SettleType = "AUTO_SETTLE"
	HandSettle SettleType = "HAND_SETTLE"
)

// 定义结构体
type SubMchApplyResponse struct {
	RetCode string `json:"ret_code"`
	RetMsg  string `json:"ret_msg"`
}

// 二级商户开户申请
func SubMchApply(env, platformId, mchId, spNo string, data SubMchApplyRequest) (*SubMchApplyResponse, error) {
	url := "https://openapi.lianlianpay.com/sp/v1/customer/access/subMchApply"
	if env == "test" {
		url = "https://test2.lianlianpay-inc.com/mpay-openapi/v1/customer/access/subMchApply"
	}
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, spNo, jsonData)
	fmt.Println("headers:", headers)
	fmt.Println("jsonData:", string(jsonData))
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("二级商户开户申请Response:", result)
	var red SubMchApplyResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
