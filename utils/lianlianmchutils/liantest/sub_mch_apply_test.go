package liantest

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianmchutils"
	"testing"
	"time"
)

func TestSubMchApply(t *testing.T) {
	Convey("商户进件", t, func() {
		lianlianmchutils.Sdk.Init(nil, []byte(merchantPrivateKeyStr), []byte(lianPublicKeyStr))
		params := lianlianmchutils.SubMchApplyRequest{}
		// 请求单号
		params.TxnSeqno = fmt.Sprint("test", time.Now().Unix())
		fmt.Println("TxnSeqno:", params.TxnSeqno)
		// 外部用户号
		params.OutUserNo = outUserNo
		// 异步通知地址
		params.NotifyURL = notifyUrl
		// 渠道类型
		params.ChannelOnlineType = "ONLINE"
		// 主体信息
		params.SubjectInfo = subjectInfo()
		// 经营信息
		params.BusinessInfo = businessInfo()
		// 特许资质信息
		//params.BusinessQualifications = businessQualifications()
		// 业务场景信息
		//params.SalesInfos = salesInfos()
		// 干系人相关信息
		params.RelatedPersonnel = relatedPersonnel()
		// 产品相关信息
		params.ProductInfos = productInfos()
		// 结算信息
		params.SettleInfo = settleInfo()
		// 协议信息
		params.ProtocolInfo = protocolInfo()
		// 默认扣费配置
		params.DeductConfigInfo = deductConfigInfo()
		resp, err := lianlianmchutils.SubMchApply(env, oidPartner, oidPartner, spNo, params)
		fmt.Println(resp)
		fmt.Println(err)
	})
}

// 主体信息
func subjectInfo() lianlianmchutils.SubjectInfo {
	/**
	 * 主体类型 （根据实际的商户主题填写）
	 * 1、SUBJECT_TYPE_INDIVIDUAL（个体户）：营业执照上的主体类型一般为个体户、个体工商户、个体经营；
	 * 2、SUBJECT_TYPE_ENTERPRISE（企业）：营业执照上的主体类型一般为有限公司、有限责任公司；
	 * 3、SUBJECT_TYPE_INSTITUTIONS（党政、机关及事业单位）：包括国内各级、各类政府机构、事业单位等（如：公安、党团、司法、交通、旅游、工商税务、市政、医疗、教育、学校等机构）；
	 * 4、SUBJECT_TYPE_OTHERS（其他组织）：不属于企业、政府/事业单位的组织机构（如社会团体、民办非企业、基金会），要求机构已办理组织机构代码证。
	 * 5、SUBJECT_TYPE_USER：个人 示例值：SUBJECT_TYPE_ENTERPRISE
	 */
	subjectInfo := lianlianmchutils.SubjectInfo{
		SubjectType: lianlianmchutils.SubjectTypeEnterprise,
	}
	businessLicense := lianlianmchutils.BusinessLicenseInfo{
		LicenseType:       "BUSINESS_LICENCE",
		LicenseImg:        "241231105101356502",
		LicenseNumber:     lianlianmchutils.PublicEncrypt(env, "91330100MA27Y5E649"),
		LicenseName:       "测试的",
		ValidityStartTime: "2014-02-22",
		ValidityEndTime:   "2035-01-01",
		BusinessScope:     "互联网支付、移动电话支付（详见《中华人民共和国支付业务许可证》）；通讯系统、信息系统的技术开发、技术服务。（依法须经批准的项目，经相关部门批准后方可开展经营活动）",
		RegisteredCapital: "1000.2",
		RealPayCapital:    "2000.5",
		RegisterDate:      "2016-07-15",
		ApprovedDate:      "2026-07-15",
	}
	addressInfo := lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "330000",
		City:        "330100",
		Area:        "330108",
		Address:     "长河街道越达巷79号1幢2楼203室",
	}
	businessLicense.AddressInfo = addressInfo
	subjectInfo.BusinessLicenseInfo = businessLicense
	identityInfo := lianlianmchutils.IdentityInfo{
		// 手持证件照，个人时必填
		OperatorsIdcard: "",
		// 法人/经营者手机号
		Phone: lianlianmchutils.PublicEncrypt(env, "15800000000"),
		/**
		 * 是否为法人手机号（true：是，false：否）默认为true
		 */
		IsPhone: true,
	}
	idInfo := lianlianmchutils.IdInfo{
		IdType:            "IDCARD",
		IdName:            lianlianmchutils.PublicEncrypt(env, "丁伟"),
		IdNo:              lianlianmchutils.PublicEncrypt(env, "321282198611305231"),
		IdFront:           "241231105101356502",
		IdBack:            "241231105101356502",
		ValidityStartTime: "2018-11-10",
		ValidityEndTime:   "2038-11-10",
	}
	identityInfo.IdInfo = idInfo
	addressInfo = lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "330000",
		City:        "330100",
		Area:        "330108",
		Address:     "长河街道越达巷79号1幢2楼203室",
	}
	identityInfo.AddressInfo = addressInfo
	subjectInfo.IdentityInfo = identityInfo
	return subjectInfo
}

func businessInfo() lianlianmchutils.BusinessInfo {
	businessInfo := lianlianmchutils.BusinessInfo{
		// 商户名称
		MerchantName:       "连连银加信息技术有限公司测试",
		MerchantShortName:  "连连银加",
		ServicePhone:       "15009456789",
		Mcc:                "4816",
		ForeignBusiness:    "N",
		ExclusiveCooperate: "N",
	}
	addressInfo := lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "330000",
		City:        "330100",
		Area:        "330108",
		Address:     "长河街道越达巷79号1幢2楼203室",
	}
	businessInfo.AddressInfo = addressInfo
	return businessInfo
}

func businessQualifications() []lianlianmchutils.BusinessQualifications {
	businessQualificationsList := []lianlianmchutils.BusinessQualifications{}
	return businessQualificationsList
}

func salesInfos() lianlianmchutils.SalesInfos {
	salesInfos := lianlianmchutils.SalesInfos{
		OfflineInfo: []lianlianmchutils.OfflineInfo{},
		WebInfo:     []lianlianmchutils.WebInfo{},
		AppInfo:     []lianlianmchutils.AppInfo{},
	}
	return salesInfos
}

func relatedPersonnel() lianlianmchutils.RelatedPersonnel {
	relatedPersonnel := lianlianmchutils.RelatedPersonnel{}
	uacInfo := lianlianmchutils.UacInfo{
		IsIdentity: "Y",
	}
	idInfo := lianlianmchutils.IdInfo{
		IdType:            "IDCARD",
		IdName:            lianlianmchutils.PublicEncrypt(env, "丁伟"),
		IdNo:              lianlianmchutils.PublicEncrypt(env, "321282198611305231"),
		IdFront:           "241231105101356502",
		IdBack:            "241231105101356502",
		ValidityStartTime: "2018-11-10",
		ValidityEndTime:   "2038-11-10",
	}
	uacInfo.IdInfo = idInfo
	addressInfo := lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "330000",
		City:        "330100",
		Area:        "330108",
		Address:     "长河街道越达巷79号1幢2楼203室",
	}
	uacInfo.AddressInfo = addressInfo
	relatedPersonnel.UACInfo = uacInfo
	adminInfo := lianlianmchutils.AdminInfo{
		AdminName:  lianlianmchutils.PublicEncrypt(env, "赵雪"),
		AdminPhone: lianlianmchutils.PublicEncrypt(env, "15858209834"),
		AdminEmail: lianlianmchutils.PublicEncrypt(env, "zhaoxue002@lianlianpay.com"),
	}
	relatedPersonnel.AdminInfo = adminInfo
	uboInfos := lianlianmchutils.UboInfos{
		// 识别方法
		IdentifyingMethod: lianlianmchutils.IdentifyingMethodGeneral,
		// 证明材料
		ProveFiles: []string{"240229200917372240"},
	}
	uboList := []lianlianmchutils.Ubo{}
	ubo := lianlianmchutils.Ubo{
		SpecialApprove: "N",
	}
	idInfo = lianlianmchutils.IdInfo{
		IdType:            "IDCARD",
		IdName:            lianlianmchutils.PublicEncrypt(env, "丁伟"),
		IdNo:              lianlianmchutils.PublicEncrypt(env, "321282198611305231"),
		IdFront:           "241231105101356502",
		IdBack:            "241231105101356502",
		ValidityStartTime: "2018-11-10",
		ValidityEndTime:   "2038-11-10",
	}
	ubo.IdInfo = idInfo
	addressInfo = lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "330000",
		City:        "330100",
		Area:        "330108",
		Address:     "长河街道越达巷79号1幢2楼203室",
	}
	ubo.AddressInfo = addressInfo
	uboList = append(uboList, ubo)
	uboInfos.UboList = uboList
	relatedPersonnel.UboInfos = uboInfos
	shareholderInfos := []lianlianmchutils.IdInfo{}
	idInfo = lianlianmchutils.IdInfo{
		IdType:            "IDCARD",
		IdName:            lianlianmchutils.PublicEncrypt(env, "丁伟"),
		IdNo:              lianlianmchutils.PublicEncrypt(env, "321282198611305231"),
		IdFront:           "241231105101356502",
		IdBack:            "241231105101356502",
		ValidityStartTime: "2018-11-10",
		ValidityEndTime:   "2038-11-10",
	}
	shareholderInfos = append(shareholderInfos, idInfo)
	relatedPersonnel.ShareholderInfos = shareholderInfos
	contactInfos := []lianlianmchutils.ContactInfo{}
	contactInfo := lianlianmchutils.ContactInfo{
		// 联系人类型
		ContactType: "BUSINESS_CONTACT_PERSON",
		// 联系人名称
		ContactName: lianlianmchutils.PublicEncrypt(env, "赵雪1"),
		// 联系人手机号
		ContactPhone: lianlianmchutils.PublicEncrypt(env, "15858209811"),
		// 联系人邮箱
		ContactEmail: lianlianmchutils.PublicEncrypt(env, "zhaoxue011@lianlianpay.com"),
	}
	contactInfos = append(contactInfos, contactInfo)
	contactInfo = lianlianmchutils.ContactInfo{
		// 联系人类型
		ContactType: "RISK_CONTACT_PERSON",
		// 联系人名称
		ContactName: lianlianmchutils.PublicEncrypt(env, "赵雪1"),
		// 联系人手机号
		ContactPhone: lianlianmchutils.PublicEncrypt(env, "15858209811"),
		// 联系人邮箱
		ContactEmail: lianlianmchutils.PublicEncrypt(env, "zhaoxue011@lianlianpay.com"),
	}
	contactInfos = append(contactInfos, contactInfo)
	contactInfo = lianlianmchutils.ContactInfo{
		// 联系人类型
		ContactType: "FIN_CONTACT_PERSON",
		// 联系人名称
		ContactName: lianlianmchutils.PublicEncrypt(env, "赵雪1"),
		// 联系人手机号
		ContactPhone: lianlianmchutils.PublicEncrypt(env, "15858209811"),
		// 联系人邮箱
		ContactEmail: lianlianmchutils.PublicEncrypt(env, "zhaoxue011@lianlianpay.com"),
	}
	contactInfos = append(contactInfos, contactInfo)
	contactInfo = lianlianmchutils.ContactInfo{
		// 联系人类型
		ContactType: "TECH_CONTACT_PERSON",
		// 联系人名称
		ContactName: lianlianmchutils.PublicEncrypt(env, "赵雪1"),
		// 联系人手机号
		ContactPhone: lianlianmchutils.PublicEncrypt(env, "15858209811"),
		// 联系人邮箱
		ContactEmail: lianlianmchutils.PublicEncrypt(env, "zhaoxue011@lianlianpay.com"),
	}
	contactInfos = append(contactInfos, contactInfo)
	relatedPersonnel.ContactInfos = contactInfos
	receiveInfo := lianlianmchutils.ReceiveInfo{
		// 收件人名称
		Recipients: "赵雪",
		// 收件人手机号
		RecipientsPhone: lianlianmchutils.PublicEncrypt(env, "15858209834"),
		// 收件人邮箱
		RecipientsEmail: lianlianmchutils.PublicEncrypt(env, "zhaoxue011@lianlianpay.com"),
	}
	addressInfo = lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "330000",
		City:        "330100",
		Area:        "330108",
		Address:     "长河街道越达巷79号1幢2楼203室",
	}
	receiveInfo.AddressInfo = addressInfo
	relatedPersonnel.ReceiveInfo = receiveInfo
	return relatedPersonnel
}

func productInfos() []lianlianmchutils.ProductInfo {
	productInfos := []lianlianmchutils.ProductInfo{}
	productInfo := lianlianmchutils.ProductInfo{
		// 产品编码
		ProductCode: "WECHAT_PAY",
		// 支付方式
		PayType: "WECHAT_NATIVE,WECHAT_JSAPI,WECHAT_APPLET",
	}
	if productInfo.ProductCode == "WECHAT_PAY" {
		productInfo.WxInfo = lianlianmchutils.WxInfo{
			WxChnlNo:   "24006513",
			WxChnlName: "连连银通电子支付有限公司",
		}
	}
	// 当产品包含为支付宝支付时，需要配置支付宝支付参数
	if productInfo.ProductCode == "ALI_PAY" {
		productInfo.AlipayInfo = lianlianmchutils.AlipayInfo{
			AlipayChnlNo:   "2088931572117510",
			AlipayChnlName: "连连银通电子支付有限公司",
		}
	}
	// 产品计费配置
	productInfo.ChargeInfos = chargeInfos(productInfo.ProductCode)
	// 产品独立配置
	productInfo.DeductConfig = deductConfig()

	productInfos = append(productInfos, productInfo)
	return productInfos
}

func chargeInfos(productCode string) []lianlianmchutils.ChargeInfo {
	chargeInfos := []lianlianmchutils.ChargeInfo{}
	chargeInfo := lianlianmchutils.ChargeInfo{
		// 计费策略
		ChargeStrategy: "FIXED_RATE",
		// 支付方式
		PayType: "ALL",
		// 单笔百分比
		Rate: "0.35",
		// 封顶金额
		UpLimit: "500000",
		// 保底金额
		DownLimit: "35000",
		// 费率等级
		RateLevel: "W3",
	}
	chargeInfos = append(chargeInfos, chargeInfo)
	chargeInfo = lianlianmchutils.ChargeInfo{
		// 计费策略
		ChargeStrategy: "FIXED_AMOUNT",
		// 支付方式
		PayType: "ALL",
		// 固定金额
		Amount: 0.01,
	}
	chargeInfos = append(chargeInfos, chargeInfo)
	return chargeInfos
}

func deductConfig() lianlianmchutils.DeductConfig {
	deductConfig := lianlianmchutils.DeductConfig{
		DeductTraderType: "SELF_DEAL",
		DeductionAvenue:  "ONLINE_DEDUCTION",
		AccountType:      "OWN_ACCOUNT",
	}
	return deductConfig
}

func settleInfo() lianlianmchutils.SettleInfo {
	settleInfo := lianlianmchutils.SettleInfo{}
	bankCardInfo := lianlianmchutils.BankCardInfo{
		// 结算卡类型
		AccountType: "BANK_ACCOUNT_CORPORATE",
		// 结算卡名称
		AccountName: lianlianmchutils.PublicEncrypt(env, "连连银通电子支付有限公司"),
		// 结算卡号
		AccountNumber: lianlianmchutils.PublicEncrypt(env, "12345678"),
		// 结算银行编码
		BankCode: "01050000",
		// 结算联行号
		CnapsCode: "105331012003",
		// 结算联行名称
		CnapsName: "中国建设银行杭州中山支行",
	}
	settleInfo.BankCardInfo = bankCardInfo
	settleMaterials := lianlianmchutils.SettleMaterials{
		OpenPermit:    "240229200917372240",
		SettleIdCard:  lianlianmchutils.PublicEncrypt(env, "240229200917372240"),
		BankCardFront: "",
		BankCardBack:  "",
		OtherFile:     []string{},
	}
	settleInfo.SettleMaterials = settleMaterials
	settleRuleConfig := lianlianmchutils.SettleRuleConfig{
		// 结算周期
		SettleCircle:        "D1",
		SettleType:          "AUTO_SETTLE",
		SettleInitialAmount: "0",
	}
	settleInfo.SettleRuleConfig = settleRuleConfig
	return settleInfo
}

func protocolInfo() lianlianmchutils.ProtocolInfo {
	protocolInfo := lianlianmchutils.ProtocolInfo{
		// 签约人
		SignPerson:    "",
		SignMethod:    "ONLINE",
		ProcotolDoc:   "240229200917372240",
		ConfirmMethod: "LEGAL_PERSON_AUTHORIZATION",
		// 授权函
		AuthorizationDoc: "240229200917372240",
	}
	return protocolInfo
}

func deductConfigInfo() lianlianmchutils.DeductConfig {
	deductConfigInfo := lianlianmchutils.DeductConfig{
		// 扣费商户类型
		DeductTraderType: "SELF_DEAL",
		DeductionAvenue:  "IMMEDIATE_DEDUCTION",
		AccountType:      "OWN_ACCOUNT",
	}
	return deductConfigInfo
}
