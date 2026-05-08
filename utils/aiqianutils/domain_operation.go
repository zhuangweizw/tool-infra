package aiqianutils

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils/aiqianutils/service"
)

// 实名个人用户
func CreatePersonalUser(aiqian *AiqianConfig, name, idCardNo, mobile string) (*CreatePersonalAccountAuthResponse, error) {
	InitService(aiqian)
	//AiQianPersonal := acaches.GetBaseConfig().ApiDomain + "/notify/personal-authentication"
	red := CreatePersonalAccountRequest{
		AuthTypeList: []int{151, 153}, //个人运营商三要素.个人人脸活体认证
		RealName:     name,
		IdCardNo:     idCardNo,
		Mobile:       mobile,
		//NotifyUrl:    AiQianPersonal, // 完成通知后的异步接口
		IsNotice:     1, //一定通知手机号
		NoticeMobile: mobile,
	}

	var createPersonalJson string

	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}

	createPersonalJson = string(data)
	var initResult []byte = service.CreatePersonalAccountRealNameWeb(createPersonalJson)
	var result CreatePersonalAccountAuthResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// 创建个人账号
func AddPersonalUser(aiqian *AiqianConfig, account, serialNo string) (*AddPersonalUserResponse, error) {
	InitService(aiqian)
	red := AddPersonalUserRequest{
		Account:  account,
		SerialNo: serialNo,
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	createPersonalJson = string(data)
	var initResult []byte = service.AddPersonalUser(createPersonalJson)
	var result AddPersonalUserResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// 查询个人用户信息
func GetPersonalUser(aiqian *AiqianConfig, account, creditCode, idCard string) (*[]GetPersonalAccountData, error) {
	InitService(aiqian)
	// 组装请求参数
	red := GetPersonalAccountRequest{
		Account:    account,
		CreditCode: creditCode,
		IdCard:     idCard,
	}
	// JSON 序列化
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	// 发送请求
	initResult := service.GetPersonalAccount(string(data))
	// 通用响应结构体（不指定 Data 类型）
	var rawResponse struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"` // 先用 `json.RawMessage` 处理 Data
	}
	// 先解析整体响应
	err = json.Unmarshal(initResult, &rawResponse)
	if err != nil {
		return nil, err
	}
	// 存储最终解析的结果
	var result []GetPersonalAccountData
	// 尝试解析 Data 为切片
	err = json.Unmarshal(rawResponse.Data, &result)
	if err == nil {
		// 成功解析为切片，直接返回
		return &result, nil
	}
	// 尝试解析 Data 为单个对象
	var singleResult GetPersonalAccountData
	err = json.Unmarshal(rawResponse.Data, &singleResult)
	if err == nil {
		// 成功解析为单个对象，转换为切片返回
		return &[]GetPersonalAccountData{singleResult}, nil
	}
	// 两种解析方式都失败，返回错误
	return nil, fmt.Errorf("数据结构不匹配: %v", err)
}

// 实名企业用户
func CreateEnterpriseAccount(aiqian *AiqianConfig, companyName, creditCode, legalPersonName, legalPersonIdCardNo, noticeMobile string) (*CreateEnterpriseAccountResponse, error) {
	InitService(aiqian)
	//AiQianEnterprise := acaches.GetBaseConfig().ApiDomain + "/notify/enterprise-authentication"
	//AiQianEnterprise := "https://db6b-2408-823c-4a14-320-bcf3-85c7-a0df-1a6f.ngrok-free.app/notify/enterprise-authentication"
	red := CreateEnterpriseAccountRequest{
		AuthTypeList:        []int{151, 153},
		CompanyName:         companyName,
		CreditCode:          creditCode,
		LegalPersonName:     legalPersonName,
		LegalPersonIdCardNo: legalPersonIdCardNo,
		AuthMode:            1,
		FaceAuthMode:        2,
		MobileRequired:      1,
		IsNotice:            1,
		NoticeMobile:        noticeMobile,
		//NotifyUrl:           AiQianEnterprise,
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	createPersonalJson = string(data)
	var initResult []byte = service.CreateEnterpriseAccount(createPersonalJson)
	var result CreateEnterpriseAccountResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// 创建企业账号
func AddEnterpriseUser(aiqian *AiqianConfig, account, serialNo, mobile string) (*AddEnterpriseUserResponse, error) {
	InitService(aiqian)
	red := AddEnterpriseUserRequest{
		Account:  account,
		SerialNo: serialNo,
		Mobile:   mobile,
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}

	createPersonalJson = string(data)
	var initResult []byte = service.AddEnterpriseUser(createPersonalJson)
	var result AddEnterpriseUserResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil

}

// 查询企业用户信息
func GetEnterpriseInfo(aiqian *AiqianConfig, account, creditCode, companyName string) (*GetEnterpriseAccountResponse, error) {
	InitService(aiqian)

	red := GetEnterpriseAccountRequest{
		Account:     account,
		CreditCode:  creditCode,
		CompanyName: companyName,
	}

	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	var initResult []byte = service.GetEnterpriseAccount(string(data))

	var result GetEnterpriseAccountResponse

	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil

}

// 创建个人签章
func CreatePersonalSeal(aiqian *AiqianConfig, account, sealNo string) (interface{}, error) {
	InitService(aiqian)
	red := PersonalSealInfo{
		HwBoardType: 1,
		Account:     account,
		SealNo:      sealNo,
		RedirectUrl: "",
		NotifyUrl:   "",
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	createPersonalJson = string(data)
	var initResult []byte = service.CreatePersonalSeal(createPersonalJson)
	var result PersonalSealResponseData
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 查询印章信息
func GetSealInfo(aiqian *AiqianConfig, account, sealNo string) (interface{}, error) {
	InitService(aiqian)
	red := GetSealInfoRequest{
		Account: account,
		SealNo:  sealNo,
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	createPersonalJson = string(data)
	var initResult []byte = service.GetPersonalSeal(createPersonalJson)
	var result GetSealInfoResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 设置默认印章
func SetDefaultSeal(aiqian *AiqianConfig, account, sealNo string) (interface{}, error) {
	InitService(aiqian)
	red := SetDefaultSealRequest{
		Account: account,
		SealNo:  sealNo,
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	createPersonalJson = string(data)
	var initResult []byte = service.SetDefaultSeal(createPersonalJson)
	var result SetDefaultSealResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 删除签章
func RemoveSeal(aiqian *AiqianConfig, account, sealNo string) (interface{}, error) {
	InitService(aiqian)
	red := RemoveSealRequest{
		Account: account,
		SealNo:  sealNo,
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	createPersonalJson = string(data)
	var initResult []byte = service.RemoveSeal(createPersonalJson)
	var result RemoveSealResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 创建企业印章
func CreateEnterpriseSeal(aiqian *AiqianConfig, account, sealNo string) (interface{}, error) {
	InitService(aiqian)
	red := CreateEnterpriseSealRequest{
		Account:     account,
		SealNo:      sealNo,
		RedirectUrl: "",
		NotifyUrl:   "",
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	createPersonalJson = string(data)
	var initResult []byte = service.CreateEnterpriseSeal(createPersonalJson)
	var result CreateEnterpriseSealResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 创建待签约文件
func CreateContract(aiqian *AiqianConfig, contractNo, contractName string, ValidityTime int, ValidityDate string, templates []Template, notifyUrl, callbackUrl, userNotifyUrl string) (*CreateContractResponse, error) {
	InitService(aiqian)

	red := CreateContractRequest{
		ContractNo:   contractNo,
		ContractName: contractName,
		ValidityTime: ValidityTime, //30
		ValidityDate: ValidityDate,
		SignOrder:    1,
		//FileIds:              nil,
		//ContractFiles:        nil,
		Templates: templates,
		//FillData:             nil,
		//ComponentData:        nil,
		//TableDatas:           nil,
		ReadSeconds: 10,
		ReadType:    2,
		NeedAgree:   1,
		//AutoExpand:           0,
		NotifyUrl:     notifyUrl,
		CallbackUrl:   callbackUrl,
		UserNotifyUrl: userNotifyUrl,
		//RedirectUrl:          "http://localhost:8002/pages/agent-distribution/join-desc",
		//RefuseOn:             0,
		//AutoContinue:         0,
		//ViewFlg:              0,
		//RedirectReturnUrl:    "http://localhost:8002/pages/agent-distribution/join-desc",
		//RedirectCompletedUrl: "http://localhost:8002/pages/agent-distribution/join-desc",
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	createPersonalJson = string(data)
	var initResult []byte = service.CreateContract(createPersonalJson)
	var result CreateContractResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// 发起合同签约
//func CreateSignContract(templateNos []string, contractConfig ContractConfig, signers []Signer) {
//	service.InitService()
//	red := SignContractRequest{
//		//ContractFiles:  nil,
//		TemplateNos:    templateNos,
//		ContractConfig: contractConfig,
//		//PageConfig:     PageConfig{},
//		//SignConfig:     nil,
//		//NotifyConfig:   NotifyConfig{},
//		//RedirectConfig: RedirectConfig{},
//		Signers: signers,
//		//AuthConfig:     AuthConfig{},
//	}
//	var createPersonalJson string
//	data, err := json.Marshal(red)
//	if err != nil {
//		fmt.Println("序列化错误无:", err)
//		return
//	}
//	createPersonalJson = string(data)
//	var initResult []byte = service.CreateSignContract(createPersonalJson)
//	var result SignContractResponse
//	err = json.Unmarshal(initResult, &result)
//	if err != nil {
//		fmt.Println("反序列化错误无:", err)
//		return
//	}
//	fmt.Println("结果:", err)
//}

// 查询合同信息
func GetContract(aiqian *AiqianConfig, contractNo string) (*GetContractResponse, error) {
	InitService(aiqian)
	red := GetContractRequest{
		ContractNo: contractNo,
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	createPersonalJson = string(data)
	var initResult []byte = service.GetContract(createPersonalJson)
	var result GetContractResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// 添加签署方`
func AddSigner(aiqian *AiqianConfig, request []AddSignerRequest) (*AddSignerResponse, error) {
	InitService(aiqian)
	var createPersonalJson string
	data, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	createPersonalJson = string(data)
	var initResult []byte = service.AddSigner(createPersonalJson)
	var result AddSignerResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// 合同预览
func PreviewContract(aiqian *AiqianConfig, contractNo, account string, isWrite int, signStrategyList []PreviewContractSignStrategyList) {
	InitService(aiqian)
	request := make([]PreviewContractRequest, 0)
	red := PreviewContractRequest{
		ContractNo:       contractNo,
		Account:          account,
		IsWrite:          isWrite,
		SignStrategyList: signStrategyList,
	}

	request = append(request, red)

	var createPersonalJson string
	data, err := json.Marshal(request)
	if err != nil {
		return
	}
	createPersonalJson = string(data)
	var initResult []byte = service.PreviewContract(createPersonalJson)
	var result PreviewContractResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return
	}
}

// 合同撤销
func ContractWithdraw(aiqian *AiqianConfig, contractNo, WithdrawReason string) {
	InitService(aiqian)

	red := ContractWithdrawRequest{
		ContractNo:       contractNo,
		WithdrawReason:   WithdrawReason,
		IsNoticeSignUser: true,
	}
	var createPersonalJson string
	data, err := json.Marshal(red)
	if err != nil {
		return
	}
	createPersonalJson = string(data)
	var initResult []byte = service.ContractWithdraw(createPersonalJson)
	var result ContractWithdrawResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return
	}
}

// 查询模板列表
func GetTemplateList(aiqian *AiqianConfig, page, rows int, templateIdent string) (*TemplateListResponse, error) {
	InitService(aiqian)

	red := TemplateListRequest{
		Page:          page, //1
		Rows:          rows, //10
		TemplateIdent: templateIdent,
	}
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	var initResult []byte = service.GetTemplateList(string(data))
	var result TemplateListResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// 下载合同
func DownloadContract(aiqian *AiqianConfig, contractNo string) (*DownloadContractResponse, error) {
	InitService(aiqian)
	red := ContractDownloadRequest{
		ContractNo: contractNo,
	}
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	var initResult []byte = service.DownloadContract(string(data))
	var result DownloadContractResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// 企业法人运营商三要素认证
func AuthCompanyMobile3(aiqian *AiqianConfig, companyName, creditCode, legalPersonName, legalPersonIdCardNo, noticeMobile string) (*AuthCompanyMobile3Response, error) {
	InitService(aiqian)
	red := AuthCompanyMobile3Request{
		CompanyName: companyName,
		CreditCode:  creditCode,
		RealName:    legalPersonName,
		IdCardNo:    legalPersonIdCardNo,
		Mobile:      noticeMobile,
	}
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	var initResult []byte = service.AuthCompanyMobile3(string(data))
	var result AuthCompanyMobile3Response
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// 认证验证码回填校验，通过后即完成实名认证
func AuthCaptchaVerify(aiqian *AiqianConfig, serialNo, captcha string) (*AuthCaptchaVerifyResponse, error) {
	InitService(aiqian)
	red := AuthCaptchaVerifyRequest{
		SerialNo: serialNo,
		Captcha:  captcha,
	}
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	var initResult []byte = service.AuthCaptchaVerify(string(data))
	var result AuthCaptchaVerifyResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// 个人运营商三要素认证请求
func AuthPersonMobile3(aiqian *AiqianConfig, name, idCardNo, mobile string) (*AuthPersonMobile3Response, error) {
	InitService(aiqian)
	red := AuthPersonMobile3Request{
		RealName: name,
		IdCardNo: idCardNo,
		Mobile:   mobile,
	}
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	var initResult []byte = service.AuthPersonMobile3(string(data))
	var result AuthPersonMobile3Response
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// 发起用户批量签署
func BatchSignByAccount(aiqian *AiqianConfig, account, mobile string, contractNos []string) (*BatchSignByAccountResponse, error) {
	InitService(aiqian)
	red := BatchSignByAccountRequest{
		Account:     account,
		Mobile:      mobile,
		IsNotice:    0,
		ContractNos: contractNos,
		//ForcedRead:   ,
		ValidateType: 1,
		//ValidateTypeList: nil,
		//RedirectUrl:      "",
	}
	data, err := json.Marshal(red)
	if err != nil {
		return nil, err
	}
	var initResult []byte = service.BatchSignByAccount(string(data))
	var result BatchSignByAccountResponse
	err = json.Unmarshal(initResult, &result)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
