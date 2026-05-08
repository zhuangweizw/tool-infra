package aiqiantest

import (
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils/aiqianutils"
	"testing"
)

const ()

// 实名个人账户
func TestCreatePersonalUserRealNameWeb(t *testing.T) {
	Convey("个人实名验证", t, func() {

		var (
			realName = "蒋皇子"
			idCardNo = ""
			mobile   = ""
		)

		aiqianutils.CreatePersonalUser(realName, idCardNo, mobile)
	})
}

// 创建个人账号
func TestAddPersonalUser(t *testing.T) {
	Convey("创建个人账号", t, func() {

		var (
			account  = "fuck"
			serialNo = "PA15020250127160423269063"
		)

		aiqianutils.AddPersonalUser(account, serialNo)
	})
}

// 查询个人用户信息
func TestGetPersonalUser(t *testing.T) {
	Convey("查询个人用户", t, func() {
		var (
			account    = ""
			creditCode = ""
			inCard     = ""
		)
		aiqianutils.GetPersonalUser(account, creditCode, inCard)
	})
}

// 实名企业用户
func TestCreateEnterpriseAccount(t *testing.T) {
	Convey("企业实名认证验证", t, func() {
		var (
			companyName         = ""
			creditCode          = ""
			legalPersonName     = ""
			legalPersonIdCardNo = ""
			//authMode            = 1 //是否开启支付宝快捷认证
			//faceAuthMode        = 2 //人脸识别方式
			//mobileRequired      = 1
			//isNotice            = 1 //是否将认证链接以短信形式通知用户
			noticeMobile = ""
		)
		aiqianutils.CreateEnterpriseAccount(companyName, creditCode, legalPersonName, legalPersonIdCardNo, noticeMobile)
	})
}

// 创建企业账号
func TestAddEnterpriseUser(t *testing.T) {
	Convey("创建企业账号", t, func() {

		var (
			account  = "qiye"
			serialNo = "CA35020250130142900086895"
		)

		aiqianutils.AddEnterpriseUser(account, serialNo, "")
	})
}

// 查询企业用户信息
func TestGetEnterpriseInfo(t *testing.T) {
	Convey("查询个人用户", t, func() {
		var (
			account     = "CA35020250217142518033884"
			creditCode  = ""
			companyName = ""
		)
		aiqianutils.GetEnterpriseInfo(account, creditCode, companyName)
	})
}

// 创建个人印章
func TestCreatePersonalSeal(t *testing.T) {
	Convey("创建个人印章", t, func() {
		var (
			//hwBoardType = 1
			account = "chengyubai"
			//sealText    = ""
			//isDefault   = 0
			sealNo = ""
			//redirectUrl = ""
			//notifyUrl   = ""
		)
		aiqianutils.CreatePersonalSeal(account, sealNo)
	})
}

// 查询印章
func TestGetPersonalSealInfo(t *testing.T) {
	Convey("查询印章", t, func() {
		var (
			account = "qiye"
			sealNo  = ""
		)
		aiqianutils.GetSealInfo(account, sealNo)
	})
}

// 设置默认印章
func TestSetDefaultSeal(t *testing.T) {
	Convey("设置默认印章", t, func() {
		var (
			account = "chengyubai"
			sealNo  = "c8f5cb48b1344b67b530cf63070ab839"
		)
		aiqianutils.SetDefaultSeal(account, sealNo)
	})
}

// 删除印章
func TestRemoveSeal(t *testing.T) {
	Convey("删除印章", t, func() {
		var (
			account = "chengyubai"
			sealNo  = "c81bf8621b5c41349f7daef5757ef6f0"
		)
		aiqianutils.RemoveSeal(account, sealNo)
	})
}

// 创建企业印章
func TestCreateEnterpriseSeal(t *testing.T) {
	Convey("创建企业印章", t, func() {
		var (
			account = "qiye"
			sealNo  = ""
			//redirectUrl = ""
			//notifyUrl   = ""
		)
		aiqianutils.CreateEnterpriseSeal(account, sealNo)
	})
}

// 创建待签约文件
func TestCreateContract(t *testing.T) {
	Convey("创建待签约文件", t, func() {

		template := make([]aiqianutils.Template, 0)

		var (
			contractNo = "c11"
			//contractName = "房屋租赁合同"
			contractName = "测试"
			validityTime = 30         //多少天内可以签
			validityDate = "20250130" //合同有效期
		)

		red := aiqianutils.Template{
			TemplateNo: "TN8585F5DAED7A4A09822C5EF744A404CB",
			//FillData:   map[string]string{"出租人": "公司", "承租人": "个人", "年": "2025", "月": "01", "日": "30"},
			FillData: map[string]string{"甲方": "签署期"},
		}
		template = append(template, red)

		aiqianutils.CreateContract(contractNo, contractName, validityTime, validityDate, template)
	})
}

// 发起签约合同
//func TestCreateSignContract(t *testing.T) {
//	Convey("发起签约合同", t, func() {
//
//		templateNos := []string{"TN4D7DD1E149064EF09227903597106108"}
//
//		red := aiqianutils.ContractConfig{
//			ContractNo:   "BZ123456789",
//			ContractName: "房屋租赁合同",
//			ValidityDate: "20250130",
//			SignOrder:    1,
//		}
//
//		result := make([]aiqianutils.Signer, 0)
//
//		red1 := aiqianutils.Signer{
//			Account:      "qiye",
//			SignKey:      "甲方",
//			ValidateType: 1,
//			NoticeMobile: "19170573081",
//			IsFixed:      0,
//		}
//		result = append(result, red1)
//
//		red2 := config.Signer{
//			Account:      "chengyubai",
//			SignKey:      "乙方",
//			ValidateType: 1,
//			NoticeMobile: "19170573081",
//			IsFixed:      0,
//		}
//
//		result = append(result, red2)
//
//		aiqianutils.CreateSignContract(templateNos, red, result)
//	})
//}

// 查询合同信息
func TestCreateSignContract(t *testing.T) {
	Convey("查询合同信息", t, func() {

		var (
			contractNo = "contract3"
		)

		aiqianutils.GetContract(contractNo)
	})
}

// 添加签署方
func TestAddSigner(t *testing.T) {
	Convey("添加签署方", t, func() {

		var (
			account    = []string{"qiye", "qiye1", "chengyubai"}
			contractNo = "c11"
		)

		request := make([]aiqianutils.AddSignerRequest, 0)

		for _, v := range account {
			if v == "qiye" {
				signStrategyList := make([]aiqianutils.AddSignerSignStrategy, 0)
				red1 := aiqianutils.AddSignerSignStrategy{ //签章策略
					AttachNo:     1,
					LocationMode: 4,
					SignKey:      "甲方",
					CanDrag:      1,
				}

				receiverFillStrategyList := make([]aiqianutils.ReceiverFillStrategy, 0)
				red2 := aiqianutils.ReceiverFillStrategy{
					AttachNo: 1,
					Key:      "甲方",
					Value:    "程宇白",
					//FillStage: 2,
				}
				receiverFillStrategyList = append(receiverFillStrategyList, red2)

				signStrategyList = append(signStrategyList, red1)
				red := aiqianutils.AddSignerRequest{
					ContractNo:               contractNo,
					Account:                  v,
					SignType:                 3,
					SignStrategyList:         signStrategyList,
					IsNotice:                 1,
					ReceiverFillStrategyList: receiverFillStrategyList,
					IsNoticeComplete:         1,
				}
				request = append(request, red)

			} else if v == "qiye1" {
				signStrategyList := make([]aiqianutils.AddSignerSignStrategy, 0)
				red1 := aiqianutils.AddSignerSignStrategy{
					AttachNo:     1,
					LocationMode: 4,
					SignKey:      "乙方",
					CanDrag:      1,
				}
				signStrategyList = append(signStrategyList, red1)

				//receiverFillStrategyList := make([]aiqianutils.ReceiverFillStrategy, 0)
				//red2 := aiqianutils.ReceiverFillStrategy{
				//	AttachNo:  1,
				//	Key:       "乙方",
				//	Value:     "",
				//	FillStage: 2,
				//}
				//receiverFillStrategyList = append(receiverFillStrategyList, red2)

				red := aiqianutils.AddSignerRequest{
					ContractNo:       contractNo,
					Account:          v,
					SignType:         3,
					SignStrategyList: signStrategyList,
					IsNotice:         1,
					//ReceiverFillStrategyList: receiverFillStrategyList,
					IsNoticeComplete: 1,
				}
				request = append(request, red)
			} else {
				signStrategyList := make([]aiqianutils.AddSignerSignStrategy, 0)
				red1 := aiqianutils.AddSignerSignStrategy{
					AttachNo:     1,
					LocationMode: 4,
					SignKey:      "丙方",
					CanDrag:      1,
				}
				signStrategyList = append(signStrategyList, red1)

				//receiverFillStrategyList := make([]aiqianutils.ReceiverFillStrategy, 0)
				//red2 := aiqianutils.ReceiverFillStrategy{
				//	AttachNo:  1,
				//	Key:       "丙方",
				//	Value:     "",
				//	FillStage: 2,
				//}
				//receiverFillStrategyList = append(receiverFillStrategyList, red2)

				red := aiqianutils.AddSignerRequest{
					ContractNo:       contractNo,
					Account:          v,
					SignType:         3,
					SignStrategyList: signStrategyList,
					IsNotice:         1,
					//ReceiverFillStrategyList: receiverFillStrategyList,
					IsNoticeComplete: 1,
				}
				request = append(request, red)
			}
		}
		aiqianutils.AddSigner(request)
	})
}

// 合同预览
func TestPreviewContract(t *testing.T) {
	Convey("合同预览", t, func() {

		templateNos := "contract6"
		account := "qiye"
		isWrite := 0

		result := make([]aiqianutils.PreviewContractSignStrategyList, 0)

		red1 := aiqianutils.PreviewContractSignStrategyList{
			AttachNo:     1,
			LocationMode: 3,
			SignKey:      "1",
			SignPage:     1,
		}

		result = append(result, red1)

		aiqianutils.PreviewContract(templateNos, account, isWrite, result)
	})
}

// 取消合同
func TestContractWithdraw(t *testing.T) {
	Convey("取消合同", t, func() {

		contractNo := "contract3"
		withdrawReason := "不行"

		aiqianutils.ContractWithdraw(contractNo, withdrawReason)
	})
}

// 查询模板列表
func TestGetTemplateList(t *testing.T) {
	Convey("查询模板列表", t, func() {

		var (
			page          = 1
			rows          = 10
			templateIdent = "TND5A932363FA24EC6AEB8A102594D475C" //模板编号
		)

		aiqianutils.GetTemplateList(page, rows, templateIdent)
	})
}

// 企业法人运营商三要素认证
func TestAuthCompanyMobile3(t *testing.T) {
	Convey("企业法人运营商三要素认证", t, func() {

		var (
			companyName = "aqtest上海尧享健康科技发展有限公司UM"
			//companyName         = "aqtest明晅物联网科技（上海）有限公司JF"
			creditCode = "TC067287332386763P"
			//creditCode          = "TC938760MA1K40HX7A"
			legalPersonName     = "丁伟"
			legalPersonIdCardNo = "321282198611305231"
			noticeMobile        = "15501500260"
		)

		aiqianutils.AuthCompanyMobile3(companyName, creditCode, legalPersonName, legalPersonIdCardNo, noticeMobile)
	})
}

// 认证验证码回填校验，通过后即完成实名认证
func TestAuthCaptchaVerify(t *testing.T) {
	Convey("认证验证码回填校验，通过后即完成实名认证", t, func() {

		var (
			serialNo = "CA30120250224135628827524"
			captcha  = "394371"
		)

		aiqianutils.AuthCaptchaVerify(serialNo, captcha)
	})
}
