package lianlianmchutils

import (
	"encoding/json"
	"fmt"
)

type SubMchBaseInfoRequest struct {
	// 经营信息
	BusinessInfo *BusinessInfoF `json:"business_info,omitempty"`
	// 特许资质
	BusinessQualifications []BusinessQualificationF `json:"business_qualifications,omitempty"`
	// 二级商户号
	MchID string `json:"mch_id"`
	// 异步通知地址
	NotifyURL string `json:"notify_url"`
	// 干系人信息，干系人信息
	RelatedPersonnel *RelatedPersonnelF `json:"related_personnel,omitempty"`
	// 主体信息
	SubjectInfo *SubjectInfoF `json:"subject_info,omitempty"`
	// 请求单号
	TxnSeqno string `json:"txn_seqno"`
}

// 经营信息
type BusinessInfoF struct {
	// 经验地址信息
	AddressInfo AddressInfoF `json:"address_info"`
	// 经营场地性质
	BusinessClassify string `json:"business_classify"`
	// 业务描述，商户描述自身业务场景，不超过500字
	BusinessDesc string `json:"business_desc"`
	// 办公场地规模
	BusinessScale string `json:"business_scale"`
	// 经营场景描述，经营场景描述
	BusinessScenarioDesc string `json:"business_scenario_desc"`
	// 是否独家合作
	ExclusiveCooperate string `json:"exclusive_cooperate"`
	// 预期交易金额
	ExpectTradeAmount string `json:"expect_trade_amount"`
	// 是否跨境业务
	ForeignBusiness string `json:"foreign_business"`
	// 经营类目，参照MCC表格
	Mcc string `json:"mcc"`
	// 商户名称
	MerchantName string `json:"merchant_name"`
	// 商户简称，1、商户简称，可能在消费者支付凭证上展示，请规避敏感词汇  2、一般不超过20个字符
	MerchantShortName string `json:"merchant_short_name"`
	// 办公面积
	OfficeSpace string `json:"office_space"`
	// 客服电话，1、请填写真实有效的客服电话，将在交易记录中向买家展示，提供咨询服务； 2、若服务商已预留客服电话，可不传，使用预留电话； 上传则使用上传的电话；
	// 未预留且未上传，则使用业务联系人电话 示例值：0758-XXXXX
	ServicePhone string `json:"service_phone"`
}

type BusinessQualificationF struct {
	// 资质文件，传上传文件的编号id
	QualificationDoc []string `json:"qualification_doc,omitempty"`
	// 特许经营许可证名称，特许经营许可名称
	QualificationName *string `json:"qualification_name,omitempty"`
	// 资质结束时间，请按照示例值填写。  示例值：2019-06-06
	ValidityEndTime *string `json:"validity_end_time,omitempty"`
	// 资质开始时间，请按照示例值填写。  示例值：2019-06-06
	ValidityStartTime *string `json:"validity_start_time,omitempty"`
}

// 协议信息，协议信息
type ProtocolInfoF struct {
	// 签约文件，1、可上传1张文件，请填写通过文件上传API预先上传文件生成好的DOCID 2、线下签约必传
	ProcotolDoc string `json:"procotol_doc"`
	// 签约方式，ONLINE：线上， OFFLINE：线下 示例值：ONLINE
	SignMethod string `json:"sign_method"`
}

// 干系人信息，干系人信息
type RelatedPersonnelF struct {
	// 管理员信息，管理员信息
	AdminInfo *AdminInfoF `json:"admin_info,omitempty"`
	// 联系人信息，联系人信息
	ContactInfos []ContactInfoF `json:"contact_infos,omitempty"`
	// 收件人信息，收件人信息
	ReceiveInfo *ReceiveInfoF `json:"receive_info,omitempty"`
	// 股东信息，股东信息
	ShareholderInfos []ShareholderInfoF `json:"shareholder_infos,omitempty"`
	// 实际控制人信息，实际控制人信息
	UACInfo *UACInfoF `json:"uac_info,omitempty"`
	// 受益人信息
	UboInfos *UboInfosF `json:"ubo_infos,omitempty"`
}

// 管理员信息，管理员信息
type AdminInfoF struct {
	// 管理员邮箱
	AdminEmail string `json:"admin_email"`
	// 管理员名称
	AdminName string `json:"admin_name"`
	// 管理员手机号，正则需满足 ^(\+?86-?)?1[3456789]\d{9}$|^(\+?)[0-9]{1,4}[-. ]?[0-9]{1,10}$
	AdminPhone string `json:"admin_phone"`
}

type ContactInfoF struct {
	// 1、用于接受开户邮件及日常业务通知。 2、需要带@，遵循邮箱格式校验，该字段需进行加密处理，加密方法详见敏感信息加密说明。
	ContactEmail string `json:"contact_email"`
	// 联系人姓名，1、该字段需进行加密处理，加密方法详见敏感信息加密说明。
	ContactName string `json:"contact_name"`
	// 1、11位数字。 2、用于连连测的重要管理信息及日常操作验证码。 3、该字段需进行加密处理，加密方法详见敏感信息加密说明。
	ContactPhone string `json:"contact_phone"`
	// 联系人类型，四个联系人必填，联系人信息可以一样
	ContactType ContactType `json:"contact_type"`
}

// 收件人信息，收件人信息
type ReceiveInfoF struct {
	// 收件地址信息
	AddressInfo AddressInfo `json:"address_info"`
	// 收件人姓名，收件人姓名
	Recipients string `json:"recipients"`
	// 收件人邮箱，收件人邮箱
	RecipientsEmail string `json:"recipients_email"`
	// 收件人手机号，收件人手机号
	RecipientsPhone string `json:"recipients_phone"`
}

type ShareholderInfoF struct {
	IDBack            string `json:"id_back,omitempty"`
	IDFront           string `json:"id_front,omitempty"`
	IDName            string `json:"id_name,omitempty"`
	IDNo              string `json:"id_no,omitempty"`
	IDType            string `json:"id_type,omitempty"`
	ValidityEndTime   string `json:"validity_end_time,omitempty"`
	ValidityStartTime string `json:"validity_start_time,omitempty"`
}

// 实际控制人信息，实际控制人信息
type UACInfoF struct {
	// 地址信息
	AddressInfo AddressInfoF `json:"address_info"`
	// 证件信息，证件信息
	IDInfo UACInfoIDInfo `json:"id_info"`
	// 是否同法人，是否同法人  Y 是  N 否
	IsIdentity string `json:"is_identity"`
}

// 地址信息
type AddressInfoF struct {
	// 详细地址，详细地址（不用带省市区了）
	Address string `json:"address"`
	// 区编码，参考省市区字典
	Area string `json:"area"`
	// 市编码，参考省市区字典
	City string `json:"city"`
	// 经纬度，经纬度
	Latitude string `json:"latitude"`
	// 经纬度，经纬度
	Longitude string `json:"longitude"`
	// 国家
	Nationality string `json:"nationality"`
	// 省编码，参考省市区字典
	Province string `json:"province"`
}

// 证件信息，证件信息
type UACInfoIDInfo struct {
	// 证件反面照片，1、如为身份证，请上传人像面照片； 如为港澳台通行证，请上传人像面反面照片； 如为护照等背面为空白版面，再次上传人像面照片即可。
	// 2、可上传1张图片，通过文件上传生成的docId
	IDBack string `json:"id_back"`
	// 证件正面照片，1、请上传带有人像面的证件照片。 2，2、可上传1张图片，通过文件上传生成的docId
	IDFront string `json:"id_front"`
	// 证件姓名，1、请填写经营者/法定代表人对应证件姓名，1~64个中文字符、英文字符、符号。 2、该字段需进行加密处理，加密方法详见敏感信息加密说明。
	IDName string `json:"id_name"`
	// 证件号码，1，填写证件号码 该字段需进行加密处理，加密方法详见敏感信息加密说明。
	IDNo string `json:"id_no"`
	// 证件类型，枚举值： IDCARD：中国大陆居民-身份证 OVERSEA_PASSPORT：其他国家或地区居民-护照
	// HONGKONG_PASSPORT：中国香港居民-来往内地通行证 MACAO_PASSPORT：中国澳门居民-来往内地通行证
	// TAIWAN_PASSPORT：中国台湾居民-来往大陆通行证 示例值：IDCARD
	IDType string `json:"id_type"`
	// 有效期结束时间，1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValidityEndTime string `json:"validity_end_time"`
	// 有效期开始时间，1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValidityStartTime string `json:"validity_start_time"`
}

// 受益人信息
type UboInfosF struct {
	// 识别方式，EXEMPTION( "豁免识别"),     SIMPLE( "简化识别"),     GENERAL( "一般识别特批")
	IdentifyingMethod string `json:"identifying_method,omitempty"`
	// 证明材料
	ProveFiles []string  `json:"prove_files,omitempty"`
	UboList    []UboList `json:"ubo_list"`
}

type UboList struct {
	// 地址信息
	AddressInfo *AddressInfo `json:"address_info,omitempty"`
	// 证件信息
	IDInfo *UboListIDInfo `json:"id_info,omitempty"`
	// -是否特批，枚举：是、否
	SpecialApprove *string `json:"special_approve,omitempty"`
}

// 证件信息
type UboListIDInfo struct {
	IDBack            string `json:"id_back,omitempty"`
	IDFront           string `json:"id_front,omitempty"`
	IDName            string `json:"id_name"`
	IDNo              string `json:"id_no"`
	IDType            string `json:"id_type"`
	ValidityEndTime   string `json:"validity_end_time"`
	ValidityStartTime string `json:"validity_start_time"`
}

// 主体信息
type SubjectInfoF struct {
	// 证照信息
	BusinessLicenseInfo *BusinessLicenseInfoF `json:"business_license_info,omitempty"`
	// 法人/经营者信息
	IdentityInfo *IdentityInfoF `json:"identity_info,omitempty"`
	// 主体类型
	//SubjectTypeIndividual = "SUBJECT_TYPE_INDIVIDUAL" //（个体户）：营业执照上的主体类型一般为个体户、个体工商户、个体经营
	//SubjectTypeEnterprise = "SUBJECT_TYPE_ENTERPRISE" //（企业）：营业执照上的主体类型一般为有限公司、有限责任公司
	SubjectType *string `json:"subject_type,omitempty"`
}

// 证照信息
type BusinessLicenseInfoF struct {
	// 注册地址信息，参考省市区字典
	AddressInfo BusinessLicenseInfoAddressInfo `json:"address_info,omitempty"`
	// 核准日期，结束时间大于开始时间。 示例值：2019-06-06
	ApprovedDate string `json:"approved_date,omitempty"`
	// 经营范围，经营范围
	BusinessScope string `json:"business_scope,omitempty"`
	// 证照图片，1、可上传1张图片，请填写通过图片上传API预先生成的doc_id。
	LicenseImg string `json:"license_img"`
	// 证照登记名称，1、请填写营业执照上的商户名称，1~128个字符，支持括号。 2、个体户营业执照若为“*”或者“***”则按“个体户_经营者姓名”格式填写，如“个体户_张三”
	// 示例值：连连银通电子支付有限公司
	LicenseName string `json:"license_name,omitempty"`
	// 证照类型，1、见《商户证照类型表》
	LicenseType string `json:"license_type,omitempty"`
	// 实缴资本，单位默认为(万元)，不需要带单位
	RealPayCapital int64 `json:"real_pay_capital,omitempty"`
	// 成立日期，结束时间大于开始时间。 示例值：2019-06-06
	RegisterDate string `json:"register_date,omitempty"`
	// 注册资本，单位默认为(万元)，不需要带单位
	RegisteredCapital int64 `json:"registered_capital,omitempty"`
	// 证照有效期结束时间，1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValidityEndTime string `json:"validity_end_time,omitempty"`
	// 证照有效期开始时间，1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValidityStartTime string `json:"validity_start_time,omitempty"`
}

// 注册地址信息，参考省市区字典
type BusinessLicenseInfoAddressInfo struct {
	// 详细地址，注册详细地址（不用带省市区了）
	Address string `json:"address"`
	// 区编码，参考省市区字典
	Area string `json:"area"`
	// 市编码，参考省市区字典
	City string `json:"city"`
	// 国家
	Nationality string `json:"nationality"`
	// 省编码，参考省市区字典
	Province string `json:"province"`
}

// 法人/经营者信息
type IdentityInfoF struct {
	// 法人地址信息
	AddressInfo IdentityInfoAddressInfoF `json:"address_info,omitempty"`
	// 生日yyyy-MM-dd
	BirthDay string `json:"birth_day,omitempty"`
	// 证件信息
	IDInfo IdentityInfoIDInfo `json:"id_info"`
	// 手持证件照，个人必填
	OperatorsIdcard string `json:"operators_idcard,omitempty"`
	// 法人/经营者手机号
	Phone string `json:"phone,omitempty"`
}

// 法人地址信息
type IdentityInfoAddressInfoF struct {
	// 详细地址，详细地址（不用带省市区了）
	Address string `json:"address"`
	// 区编码，参考省市区字典
	Area string `json:"area"`
	// 市编码，参考省市区字典
	City string `json:"city"`
	// 经纬度
	Latitude string `json:"latitude,omitempty"`
	// 经纬度
	Longitude string `json:"longitude,omitempty"`
	// 国家
	Nationality string `json:"nationality"`
	// 省编码，参考省市区字典
	Province string `json:"province"`
}

// 证件信息
type IdentityInfoIDInfo struct {
	// 证件反面照片，1、如为身份证，请上传人像面照片； 如为港澳台通行证，请上传人像面反面照片； 如为护照等背面为空白版面，再次上传人像面照片即可。
	// 2、可上传1张图片，通过文件上传生成的docId
	IDBack string `json:"id_back"`
	// 证件正面照片，1、请上传带有人像面的证件照片。 2，2、可上传1张图片，通过文件上传生成的docId
	IDFront string `json:"id_front"`
	// 证件姓名，1、请填写经营者/法定代表人对应证件姓名，1~64个中文字符、英文字符、符号。 2、该字段需进行加密处理，加密方法详见敏感信息加密说明。
	IDName string `json:"id_name"`
	// 证件号码，1，填写证件号码 该字段需进行加密处理，加密方法详见敏感信息加密说明。
	IDNo string `json:"id_no"`
	// 证件类型，枚举值： IDCARD：中国大陆居民-身份证 OVERSEA_PASSPORT：其他国家或地区居民-护照
	// HONGKONG_PASSPORT：中国香港居民-来往内地通行证 MACAO_PASSPORT：中国澳门居民-来往内地通行证
	// TAIWAN_PASSPORT：中国台湾居民-来往大陆通行证 示例值：IDCARD
	IDType string `json:"id_type"`
	// 有效期结束时间，1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValidityEndTime string `json:"validity_end_time"`
	// 有效期开始时间，1、必填，请按照示例值填写。 2、结束时间大于开始时间。 示例值：2019-06-06
	ValidityStartTime string `json:"validity_start_time"`
}

// 定义结构体
type SubMchBaseInfoResponse struct {
	RetCode string `json:"ret_code"`
	RetMsg  string `json:"ret_msg"`
}

// 二级商户基本信息修改
func SubMchBaseInfo(env, platformId, mchId, spNo string, data SubMchBaseInfoRequest) (*SubMchBaseInfoResponse, error) {
	url := "https://openapi.lianlianpay.com/sp/v1/customer/modify/subMchBaseInfo"
	if env == "test" {
		url = "https://test2.lianlianpay-inc.com/mpay-openapi/v1/customer/modify/subMchBaseInfo"
	}
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetOpenApiHeaders(env, platformId, mchId, "", jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		fmt.Println("response err:", err)
	}
	result := string(responseData)
	fmt.Println("二级商户基本信息修改Response:", result)
	var red SubMchBaseInfoResponse
	if err = json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
