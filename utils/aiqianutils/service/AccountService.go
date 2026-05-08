package service

import (
	"gitlab.richmall.com.cn/tool/infra/utils/aiqianutils/httpUtils"
	"log"
)

// 实名个人用户
func CreatePersonalAccountRealNameWeb(dataJson string) []byte {
	apiUrl := "auth/person/identifyUrl"
	log.Println("实名认证个人账号--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 创建个人账号
func AddPersonalUser(dataJson string) []byte {
	apiUrl := "v2/user/addPersonalUser"
	log.Println("添加个人账号--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 查询个人账号
func GetPersonalAccount(dataJson string) []byte {
	apiUrl := "user/getUser"
	log.Println("查询个人账号--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 实名企业账号
func CreateEnterpriseAccount(dataJson string) []byte {
	apiUrl := "auth/company/identifyUrl"
	log.Println("实名认证企业账号--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 创建企业账号
func AddEnterpriseUser(dataJson string) []byte {
	apiUrl := "v2/user/addEnterpriseUser"
	log.Println("创建企业账号--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 查询企业账号
func GetEnterpriseAccount(dataJson string) []byte {
	apiUrl := "user/getCompUser"
	log.Println("查询个人账号--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 创建个人印章
func CreatePersonalSeal(dataJson string) []byte {
	apiUrl := "seal/makePersonSealOnline"
	log.Println("创建个人印章--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 查询印章
func GetPersonalSeal(dataJson string) []byte {
	apiUrl := "user/getUserSeals"
	log.Println("查询印章--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 设置默认印章
func SetDefaultSeal(dataJson string) []byte {
	apiUrl := "user/setDefaultSeal"
	log.Println("设置默认印章--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 删除印章
func RemoveSeal(dataJson string) []byte {
	apiUrl := "user/removeSeal"
	log.Println("删除印章--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 创建企业印章
func CreateEnterpriseSeal(dataJson string) []byte {
	apiUrl := "seal/makeOnline"
	log.Println("创建企业印章--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 创建待签约文件
func CreateContract(dataJson string) []byte {
	apiUrl := "contract/createContract"
	log.Println("创建待签约文件--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 发起合同签署
//func CreateSignContract(dataJson string) []byte {
//	apiUrl := "v2/contract/initiateUrl"
//	log.Println("创建合同--------")
//	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
//	if err != nil {
//		log.Println("请求失败：", err)
//	}
//	return response
//}

// 查询合同信息
func GetContract(dataJson string) []byte {
	apiUrl := "contract/getContract"
	log.Println("创建待签约文件--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 添加签署方
func AddSigner(dataJson string) []byte {
	apiUrl := "contract/addSigner"
	log.Println("添加签署方--------")
	response, err := httpUtils.SendRequest2(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 合同预览
func PreviewContract(dataJson string) []byte {
	apiUrl := "contract/previewContract"
	log.Println("合同预览--------")
	response, err := httpUtils.SendRequest2(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 取消合同
func ContractWithdraw(dataJson string) []byte {
	apiUrl := "contract/withdraw"
	log.Println("取消合同--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 查询模板列表
func GetTemplateList(dataJson string) []byte {
	apiUrl := "template/list"
	log.Println("查询模板列表--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 下载合同
func DownloadContract(dataJson string) []byte {
	apiUrl := "contract/downloadContract"
	log.Println("下载合同--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 企业法人运营商三要素认证
func AuthCompanyMobile3(dataJson string) []byte {
	apiUrl := "auth/company/mobile3"
	log.Println("企业法人运营商三要素认证--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 认证验证码回填校验，通过后即完成实名认证。
func AuthCaptchaVerify(dataJson string) []byte {
	apiUrl := "auth/captcha/verify"
	log.Println("认证验证码回填校验--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 个人运营商三要素认证请求
func AuthPersonMobile3(dataJson string) []byte {
	apiUrl := "auth/person/mobile3"
	log.Println("个人运营商三要素认证请求--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}

// 发起用户批量签署
func BatchSignByAccount(dataJson string) []byte {
	apiUrl := "v2/contract/batchSignByAccount"
	log.Println("发起用户批量签署--------")
	response, err := httpUtils.SendRequest(apiUrl, dataJson, nil)
	if err != nil {
		log.Println("请求失败：", err)
	}
	return response
}
