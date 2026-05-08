package lian_p_test

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianmchutils"
	"testing"
	"time"
)

//-----BEGIN PUBLIC KEY-----
//MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQCSS/DiwdCf/aZsxxcacDnooGph3d2JOj5GXWi+
//q3gznZauZjkNP8SKl3J2liP0O6rU/Y/29+IUe+GTMhMOFJuZm1htAtKiu5ekW0GlBMWxf4FPkYlQ
//kPE0FtaoMP3gYfh+OwI+fIRrpW3ySn3mScnc6Z700nU/VYrRkfcSCbSnRwIDAQAB
//-----END PUBLIC KEY-----

const lianPublicKeyStr = `-----BEGIN PUBLIC KEY-----
MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQCSS/DiwdCf/aZsxxcacDnooGph3d2JOj5GXWi+
q3gznZauZjkNP8SKl3J2liP0O6rU/Y/29+IUe+GTMhMOFJuZm1htAtKiu5ekW0GlBMWxf4FPkYlQ
kPE0FtaoMP3gYfh+OwI+fIRrpW3ySn3mScnc6Z700nU/VYrRkfcSCbSnRwIDAQAB
-----END PUBLIC KEY-----`

//const merchantPrivateKeyStr = `-----BEGIN RSA PRIVATE KEY-----
//MIICXQIBAAKBgQDopTeLUex6TWL0ga2vw83m3pqAIhrRnmsWvqnm8fztmAHVBTyP
//sUyk19hE8qksxn28V6Zkmse7VznaGt7smhZ4SkRkby3atZE0k7u6ubOoE68sVR9p
//utj8vD8NLCnLrldAsbcZK8VMxkDfkEsX/k8jQL+a2Iv2sr7A4FnQd3EamwIDAQAB
//AoGBAI9Nnf46k3DulELKUmOPOBi7C+5bk6uFaq+S+HMiokr0NES0Og7FBtIPhs9J
//rj2/cpn+X6de1CMo4qDfpmuVqrp3BxpuhJSLkb9o2Gxjp5fatnDMjbAGQokln0fv
//qKfulGW86aDQ4mM3imzVM+i9XyY8wredsP0W5A53CXdplQ0ZAkEA/1M90J61nwnl
//pgW7AGVaDOe59NZO4ci1pgzGKCofL58yo61knA5GkOqhk2z1S98dBAaMYG/7Jp0+
//vwOV8gfW7wJBAOlCoT9Si4vyJmixVIC7xL5m1K6c2NiNfo4HbKI/QZuGvCvikTrJ
//zQCL0bCjYCT1neuLrkJ7VBTypHMnwVdTFxUCQQCRrNzH+sWFSBBO+VYIk8sdMdlX
//aC75g5qgcwlcQSwp75rk6DlPEJYSeMxXYQNTlqjncxUEsN+K2IzETzduMCrhAkBK
//qWIVc6VpAPQcVI5YukFKNH3k+h1Ki1ezvFqgQCEO1/yJC3cy2v78KsTOhiyzB88p
//Ysc/TlxmbBgJJ/NxsQ3VAkAPfqUDorWNFq2p1B3mRSlgB2bM0o7W3usAwHYinVwn
//4oNP6zncQDgwm0K0LOz2MtXnfA7lUJRz8ERraJFRhwE1
//-----END RSA PRIVATE KEY-----`

// const merchantPublicKeyStr = `-----BEGIN PUBLIC KEY-----
// MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQDw/pmpStlt1CV31+azu/YEVGy3
// vpMArJMO1cxE1wOEH/+VVpT8Tm9ekpX5ZBOM8iJ4RsHoY1E71z73mzbWSSaSkvkP
// +6FsOoTENXCAvfQ1plejq47c+tU5ouQP+EJ2KlJthkUnH658iC0MPf6opJL8o6NK
// T7CDE9q4Zrt9S0skjQIDAQAB
// -----END PUBLIC KEY-----`
const merchantPrivateKeyStr = `-----BEGIN RSA PRIVATE KEY-----
MIIEowIBAAKCAQEA0lEL709JuEVTuouu+Iz9rzNwr3mJVy9btwxy0A/2OsjqFO4d
WFv14qStpDvPnnWnIyqQuNkqhmR65P1z1wqwlEfv4HUO4GJbRisjOg2tLZ/2GL6w
utOwfJQ6qPpwowDq9BLoEkF3kfugkRNpEKufwHWoDpHQ0pw6GptJvITrvUqLSgkg
GbhDyxGhXOKyEkmSWts5tbA7+LyEwEwIRPaTq4TCSglX6BdFuYL83ngRWc6Te/mS
DdIHXC8z1HodYaG+czMbjYtAJ9suae+POdvTRwHabmCQiZ1ZudHeE1Kx0uDZrx+W
uVWMIxPcBarZqfW5sAK3+O83ulH1xHVOL7lbMwIDAQABAoIBAACbRTqKcv76DDTE
hFupJG4l6tRGuHOs6knL2mTpNt+ShsJKsYD4uuvNZ8bKeV3Onw3F6Kbv0WST05rn
dDcRi9LRpkpya/mPrw2zwCVBttcj1/TYT/Ap/h9N2iF0n3CI5ySPDWZIFA0yuZLR
iIMIy6wlareoCf8hfjVnbz4A8CEanZZbDjpMkgdKRsazGvygUVg2FfYEQZBBlOSy
ZP6/1BGUim72VMCVXEzhns7Hry+sBqMtLdfp2UW5Y7K9zpzLvBWHo7+DjFhuR5tO
+jum2VqDWFLCNTU84J7lC/GGtylHeF93mmWaCIkxlmCJZJyiw6pzoVTliHQKCQDt
j61caGkCgYEA/LFhioHNzqho3Ay1skIgC6ko2TDOSkf3AiZInBVjP4CFA1uLN/Ad
sF7UEj1aoYYVeCJZ3GCZwK9UjCu6tyoomRld1GTU0rHDpb6Ojg3wmAUTqho/CU1l
1V1gPtrgEYj8ISBRetqqpd1LyU6kkgJPmipPIob/V55Zb+7yrbbDYp0CgYEA1RGw
Ro1ab+gAuSezhOrW8PuceMLlOMj0twzBeC51xr8rEjqp2wFNuD5Yply5P+/hUpw+
KK79x+5T/NCyuru+Y0ypjr1OUmZYf77nuIfp3qlHzqoZclBrLfte4NCdCfJZrc5/
u2xOm3e7HAdAUnOrIfBOSjvwwYkGAn9pbRtipA8CgYEArVx8kOvQ6LD9j8pgdXWM
SrO5RJiJTsjkm+Lr+blqp8xidRU/BBeGJtRIJmNVZG97Fzpp8BmOInWnSatOpA8W
X0LZ7rdmk05F7dY4Mxk5MPJ6tT7gdF9XN/Sh7T14cE9MuuVTQTf3z2dtcSS1Hz7a
oefY9tUrJU+MCJEkiS1UCrkCgYB4rOIHs3trMh1mwKOePluqdPc0Nj4ZIUfofOL+
rGGsRQ2h73PQRDa+iSEwaAfLvJMDdNaHuESn/cW3xIPV2wuDtiG6ZGF9rdWl1Hvt
OZ0trPasiA6NfhqWGm6sKbsnrQk5tWEGx9rllrR0tW6qxDRCrpXI2ZYMJw0uUPdn
AkGl5QKBgEQ0JcVnEIacQnpqpfuPKDL36aXqZ5NcK6CDmEDqFlmPFKJDddxe816l
QVaJcAz+ZpqMr4lIDmDvavzQTg8De+VOIrmeTfRVHCA2eNfbikon4L39bvT3124q
8rl3YjxvZH1M/TrJ8XnlE023e1YqUIqLrLLrC8y2MljQmDhWjUWp
-----END RSA PRIVATE KEY-----`
const merchantPublicKeyStr = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA0lEL709JuEVTuouu+Iz9
rzNwr3mJVy9btwxy0A/2OsjqFO4dWFv14qStpDvPnnWnIyqQuNkqhmR65P1z1wqw
lEfv4HUO4GJbRisjOg2tLZ/2GL6wutOwfJQ6qPpwowDq9BLoEkF3kfugkRNpEKuf
wHWoDpHQ0pw6GptJvITrvUqLSgkgGbhDyxGhXOKyEkmSWts5tbA7+LyEwEwIRPaT
q4TCSglX6BdFuYL83ngRWc6Te/mSDdIHXC8z1HodYaG+czMbjYtAJ9suae+POdvT
RwHabmCQiZ1ZudHeE1Kx0uDZrx+WuVWMIxPcBarZqfW5sAK3+O83ulH1xHVOL7lb
MwIDAQAB
-----END PUBLIC KEY-----`
const outUserNo = "test1218999"
const notifyUrl = "http://www.baidu.com"
const env = "test"
const oidPartner = "402501070000101000"
const spNo = "602303290000064192"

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
		LicenseNumber:     lianlianmchutils.PublicEncrypt(env, "91310118MA1JLNG568"),
		LicenseName:       "上海享米信息科技有限公司",
		ValidityStartTime: "2014-02-22",
		ValidityEndTime:   "2035-01-01",
		BusinessScope:     "一般项目：技术服务、技术开发、技术咨询、技术交流、技术转让、技术推广：健康咨询服务（不含诊疗服务）：数字技术服务：远程健康管理服务：人工智能行业应用系统集成服务：人工智能应用软件开发：软件开发：国内贸易代理：组织文化艺术交流活动：社会经济咨询服务：市场营作：计算机系统服务：人工智能硬件销售：光电子器件销售：计算机软硬销策划：会议及展览服务：动漫游戏开发：广告设计、代理：图文设计制件及辅助设备零售：软件销售：日用百货销售：化妆品零售：箱包销售：文具用品零售：工艺美术品及礼仪用品销售（象牙及其制品除外）：体育用品及器材零售：电子产品销售：家用电器销售：通讯设备销售，办公用品销售：货物进出口：技术进出口。（除依法须经批准的项目外，凭营业执照依法自主开展经营活动）许可项目：广播电视节目制作经营：第二类增值电信业务。（依法须经批门批准文件或许可证件为准）准的项目，经相关部门批准后方可开展经营活动，具体经营项目以相关部",
		RegisteredCapital: "1000",
		RealPayCapital:    "1000",
		RegisterDate:      "2016-12-30",
		ApprovedDate:      "2024-08-28",
	}
	addressInfo := lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "330000",
		City:        "330100",
		Area:        "330108",
		Address:     "上海宝山区华灵路1581弄11号202",
	}
	businessLicense.AddressInfo = addressInfo
	subjectInfo.BusinessLicenseInfo = businessLicense
	identityInfo := lianlianmchutils.IdentityInfo{
		// 手持证件照，个人时必填
		OperatorsIdcard: "",
		// 法人/经营者手机号
		Phone: "OkxvIC2SK3EWb4zQcfmbXatfdS2rNebqnbS3/MFWjnQN8irlw9kBKTdthsrgVPNR0tH4mbLf9wzfwc5VMqNj7eZ11kcZqhSN6xVHSrvTTaGmh0LjTVwBX+ITrOXX7nWrg4vEllnHparLH0HGxYvsC73Ly8bpA15nYNNJ2qoobi8=",
		/**
		 * 是否为法人手机号（true：是，false：否）默认为true
		 */
		IsPhone: true,
		Age:     49,
	}
	idInfo := lianlianmchutils.IdInfo{
		IdType:            "IDCARD",
		IdName:            lianlianmchutils.PublicEncrypt(env, "岳树春"),
		IdNo:              lianlianmchutils.PublicEncrypt(env, "32901119761202039X"),
		IdFront:           "241231105101356502",
		IdBack:            "241231105101356502",
		ValidityStartTime: "2024-11-08",
		ValidityEndTime:   "9999-12-31",
	}
	identityInfo.IdInfo = idInfo
	addressInfo = lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "330000",
		City:        "330100",
		Area:        "330108",
		Address:     "上海宝山区华灵路1581弄11号202",
	}
	identityInfo.AddressInfo = addressInfo
	subjectInfo.IdentityInfo = identityInfo
	return subjectInfo
}

func businessInfo() lianlianmchutils.BusinessInfo {
	businessInfo := lianlianmchutils.BusinessInfo{
		// 商户名称
		MerchantName:       "上海享米信息科技有限公司",
		MerchantShortName:  "享米",
		ServicePhone:       "021-36531789",
		Mcc:                "4816",
		BusinessDesc:       "线上超市",
		OfficeSpace:        "100㎡",
		BusinessClassify:   "零售",
		ExpectTradeAmount:  "3000",
		ForeignBusiness:    "N",
		ExclusiveCooperate: "N",
		BusinessScale:      "20000㎡",
		AddressInfo: lianlianmchutils.AddressInfo{
			Nationality: "CHN",
			Province:    "200000",
			City:        "200000",
			Area:        "201799",
			Address:     "上海市青浦区华新镇华腾路1288号1幢3层G区343室",
		},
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
		IdName:            lianlianmchutils.PublicEncrypt(env, "岳树春"),
		IdNo:              lianlianmchutils.PublicEncrypt(env, "32901119761202039X"),
		IdFront:           "241231105101356502",
		IdBack:            "241231105101356502",
		ValidityStartTime: "2024-11-08",
		ValidityEndTime:   "9999-12-31",
	}
	uacInfo.IdInfo = idInfo
	addressInfo := lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "200000",
		City:        "200000",
		Area:        "201900",
		Address:     "上海宝山区华灵路1581弄11号202",
	}
	uacInfo.AddressInfo = addressInfo
	relatedPersonnel.UACInfo = uacInfo
	adminInfo := lianlianmchutils.AdminInfo{
		AdminName:  lianlianmchutils.PublicEncrypt(env, "岳树春"),
		AdminPhone: lianlianmchutils.PublicEncrypt(env, "13817513765"),
		AdminEmail: lianlianmchutils.PublicEncrypt(env, "13817513765@163.com"),
	}
	relatedPersonnel.AdminInfo = adminInfo
	uboInfos := lianlianmchutils.UboInfos{
		// 识别方法
		IdentifyingMethod: lianlianmchutils.IdentifyingMethodGeneral,
		// 证明材料
		ProveFiles: []string{"240229200917372240"},
	}
	var uboList []lianlianmchutils.Ubo
	ubo := lianlianmchutils.Ubo{
		SpecialApprove: "N",
	}
	idInfo = lianlianmchutils.IdInfo{
		IdType:            "IDCARD",
		IdName:            lianlianmchutils.PublicEncrypt(env, "岳树春"),
		IdNo:              lianlianmchutils.PublicEncrypt(env, "32901119761202039X"),
		IdFront:           "241231105101356502",
		IdBack:            "241231105101356502",
		ValidityStartTime: "2024-11-08",
		ValidityEndTime:   "9999-12-31",
	}
	ubo.IdInfo = idInfo
	addressInfo = lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "200000",
		City:        "200000",
		Area:        "201900",
		Address:     "华灵路1581弄11号202",
	}
	ubo.AddressInfo = addressInfo
	uboList = append(uboList, ubo)
	uboInfos.UboList = uboList
	relatedPersonnel.UboInfos = uboInfos
	var shareholderInfos []lianlianmchutils.IdInfo
	idInfo = lianlianmchutils.IdInfo{
		IdType:            "IDCARD",
		IdName:            "cE9Q311imE7uYJdWKXNpWYxPtE16nGACNwMmWQTFpavR9fYau/ftD2f+ylXhHzJT1VnB3zGWRcnvdErclo3thKVssP7K7YnzOg9dwt4wo2S2Lhoop2gEtxCTYM07LoyfhvYxjfsoEQb3vWq1DMmzhAk1fBtVuBnZ5ojQlYdL72k=",
		IdNo:              "NPlfulGV1gaerT9FD/7Lj6BDA07TjNQtOTR4VesJnkRTlhMfJyz4SC1ztKzvk7gAfWQv0hAGjmtiKsjO+ciFPb2iwtHiqrrYagedFVdekGE4uTA/ckFoTiP4YxssBzfMoHxXOB8jnS+s2ubF16WMdj1OIoZ8ytkRt6iilPwiUik=",
		IdFront:           "241231105101356502",
		IdBack:            "241231105101356502",
		ValidityStartTime: "2007-08-27",
		ValidityEndTime:   "2027-08-27",
	}
	shareholderInfos = append(shareholderInfos, idInfo)
	relatedPersonnel.ShareholderInfos = shareholderInfos
	contactInfos := []lianlianmchutils.ContactInfo{}
	contactInfo := lianlianmchutils.ContactInfo{
		// 联系人类型
		ContactType: "BUSINESS_CONTACT_PERSON",
		// 联系人名称
		ContactName: "hDl/Rw9Wq9Nk/y1v09D9QVAzveMOblPnCPUQOhWsxaXsZn+dDzI0/LB1uew+IKes95uqCq/AIKZxrQVMuhvy+rTXnsr+hNlHBVhXdo1m8ZL6SpMdVniV/KN8iiiBZ4vGotyN7eqXwmVTOTDjVbiSmk92htGNiXkRbq8RxW6kupA=",
		// 联系人手机号
		ContactPhone: "YX4Hi3/IMWFNjFGl1pl2RdKEi0VOaz5au423sKQlUAAYRYK4FGyF5DC9HdgQDCLA/MRGiZpVXBmq19f9RgTtXGj+S01U+PrOkqR2WvX9//c35lmkS2gbLqA7rYJuSrgV2Kz240NZ4jjSLDIx/pRyn3Og2Aq66mifk3dRrhy3TR0=",
		// 联系人邮箱
		ContactEmail: "VHpWTx9cE04DqwJ39BJYg4t/oM2eCoXv+8jabPMGUkwY9aoCEq28lGJ/t6Dold+aj7MegyUAK1j5SkLVnR3QWGhJtfq8xuVLTmVmpp1OoS6Xh06oye2/2HdXvvuMj7bHpgqq2DUu2FUpu6ufEWACv57qfcBZ4E2db/kxh0gub0A=",
	}
	contactInfos = append(contactInfos, contactInfo)
	contactInfo = lianlianmchutils.ContactInfo{
		// 联系人类型
		ContactType: "RISK_CONTACT_PERSON",
		// 联系人名称
		ContactName: "i8NGajVdgDi3xnzcZRCMqci9v1EMyI/4Fr23RNoGap+x2W+R06UxKwTUKizbnj5Crx9aTYlnLjHc3mV/y7zkbq1O6d5jc1aOGegkWwRgerbv3z/M486XDWAZvhCkpqNbI6xN+Qj+6esBmTop/vTIZoVxSNsGh/9Bzx66Cl88ESk=",
		// 联系人手机号
		ContactPhone: "VfYyVgpvtnA+PEd2eljr4uSjKmKx/QXJyp5I2rQpHIm8yBp77eJccpKtQZFri8gFlZjABAUaSfzelOF7xMNbCmmJk0DrFyYQ+a7R0GmOn9tPHyqaFiZFiWXCaiLZpBDkFxiaO5Y/oum+c2LxTBUfb8/TnnOKaTTMsMiYYT7qjcg=",
		// 联系人邮箱
		ContactEmail: "MBB8DwVVbDGeRxBbdt0zjoAQpCsGcEI/zFsGsNM5rL6DdH/zp8aKuOyVoCY58uVwB1SYtRnEDiSwP3MSUWcTgpJrhSkt2J8IqfKpbr1s735/WvIJBzMsHXZpJhPKdwvXdegq7Mb/SX6PxkXc65CT2SY55z+L++6mQYl4OkQkLk4=",
	}
	contactInfos = append(contactInfos, contactInfo)
	contactInfo = lianlianmchutils.ContactInfo{
		// 联系人类型
		ContactType: "FIN_CONTACT_PERSON",
		// 联系人名称
		ContactName: "izVZb7pYPp/QQLfsqaEJR0hkdSPooB+ZhFthp84Kxn1AvIONlvVES658Deze5Q33qkJ5oD0CtK0ONC24X3AA9fejcZuSvrpIwXmp9iG2UdR364F5FjcUvgBqdOWiXXAeOhMD1SbTyXSAQcbfEPfM9cFPWOuOvIeYI7xwGL9TcnM=",
		// 联系人手机号
		ContactPhone: "Y1UhGwTCjgd7SY3vL354WvvdaXtcOBtzd9PsPXBJQzkGapPFU5z2vJUjbZDOgMRjnNyMzAW2N5BqkVZmQeBCoCS/SV+KVkRpZfEbZg0C8lQxjVjyCoN0ZYQkWjE3Bf4oif56NtHGiIDosS0ea7Bt/G8/VYUgyw1OuGYILsEb37s=",
		// 联系人邮箱
		ContactEmail: "hXU/zfwH+lRfrWm22PY6QIWE3X6JwTHKSR5ZZfBwOZGyQsXZMwSMk9IGV3PoNwDeoFfeYSnDF0/2AFNFKgMfQ6yEMSxtcTJWayHAosHA9e96hTkqgyidCeCjPpne3vf22Eh/2SQLLCVmAhzbVwt1nRkam1wmqBK4R1Za1wkURQY=",
	}
	contactInfos = append(contactInfos, contactInfo)
	contactInfo = lianlianmchutils.ContactInfo{
		// 联系人类型
		ContactType: "TECH_CONTACT_PERSON",
		// 联系人名称
		ContactName: "gxDQwShodCeNJ6p+CaXTmJmeJuNHvKPx8MQESpTfqLlsknt2PBdqguh4bCYwLFP8OrwVSyvg7gx1FYNVStGHWQIasXixRQfbiv8CsGk/xprAnncPdcfgTTlh8FIep89RPIKJxxUBqvOeS/qO9dqHKGX0Pj06ZEWctLwXW3htPoY=",
		// 联系人手机号
		ContactPhone: "bmSV+mX9jW7vrHW8ISt+i3/MWyB1FbvT2tmXO7ZK/R6P7LLaXao8WygyChmXyg5Mw/sx7XxkaBRmf/6F/EcLXT/XBdQqJ3dYi3nWuSGRC6NWzpHJ9tYwP8O4yhOIdstUgrwRlnZlB9F+gw4ZGCeDrLKjq8Aw9K7RPDKs5XMZzrE=",
		// 联系人邮箱
		ContactEmail: "bzxm35cDSlJZyguSWcaeHkjzrgO8Dj79Lhpm8Vig8FOpgSxgp9z6Ijhe086lvkPGlepgb12KfGRc8NsVTtBfPrirhtQq9XHSkIqhP+AXkfaUvtq57lF2GoyqwTto9cCrEuywSz9VDtN0HR0FMrEetsYPF//FgLdbxOqmnu31ZMU=",
	}
	contactInfos = append(contactInfos, contactInfo)
	relatedPersonnel.ContactInfos = contactInfos
	receiveInfo := lianlianmchutils.ReceiveInfo{
		// 收件人名称
		Recipients: "岳树春",
		// 收件人手机号
		RecipientsPhone: lianlianmchutils.PublicEncrypt(env, "13817513765"),
		// 收件人邮箱
		RecipientsEmail: lianlianmchutils.PublicEncrypt(env, "13817513765@163.com"),
	}
	addressInfo = lianlianmchutils.AddressInfo{
		Nationality: "CHN",
		Province:    "200000",
		City:        "200000",
		Area:        "201900",
		Address:     "华灵路1581弄11号202",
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
			WxChnlName: "享米防邮",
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
		AccountName: "a3sRXKH7iyTYn9F+0c5ArweH7iN8cCMsYs0TLzE/SI9Yuf2KbjOXJ8vvv+NwbDdOtit+rUr2/YBFrRyJgIRB4fs7Ji6rV4Q3I8WlDX2B1ENTfAlRzdnqC7KtYap2qFgrCjK9JUWJ5owmEVk70a30EMFcTflHzS0JXJ3KU+6QoiI=",
		// 结算卡号
		AccountNumber: "JdgeG+qAoQ3poY84dmbItpQECtVyYBs4Wus0n0aTb/BsPMVtY0Ci8MG7IrfnXFS3K2i0JRBKR3ofoAMZkIve+Cyqt71AligEUnGSfjLc2LcxSfxjwq312Z0FLaq1o3INH8oDH425lsUjHsgXeOf8x6fwoXay1yNolfelPcbs/nI=",
		// 结算银行编码
		BankCode: "01050000",
		// 结算联行号
		CnapsCode: "105331012003",
		// 结算联行名称
		CnapsName: "中国农业银行股份有限公司上海定西路支行",
	}
	settleInfo.BankCardInfo = bankCardInfo
	settleMaterials := lianlianmchutils.SettleMaterials{
		OpenPermit:    "240229200917372240",
		SettleIdCard:  "e2M92G3Uer71eei3pmWdj578WawgaUR7NrRQ+bjU/12r7KGWenQf3MgVN4XoA4jarA9qcRDRzwIr3d0+aBtHLcFzHggT5c0kDB1MGgbO7A8jpPr7MfZ7woFjBVFrABU+vGirHMKcxFJPEWVUS+HYQTfUOd1CUvkYJybEuAul75g=",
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
