package lianlianutils

const LianDomain = "https://accpapi-ste.lianlianpay-inc.com"
const LianEnvTest = "test"
const LianEnvProduction = "production"
const LianRedOk = "0000" // 连连支付返回成功

// 定义不同环境的域名
var LianDomains = map[string]string{
	"production": "https://accpapi.lianlianpay.com",         // 生产环境
	"test":       "https://accpapi-ste.lianlianpay-inc.com", // 测试环境
}

var LianFileDomains = map[string]string{
	"production": "https://accpfile.lianlianpay.com",         // 生产环境
	"test":       "https://accpfile-ste.lianlianpay-inc.com", // 测试环境
}

// 加密方式码
var LianGwDomains = map[string]string{
	"production": "https://accpgw.lianlianpay.com",         // 生产环境
	"test":       "https://accpgw-ste.lianlianpay-inc.com", // 测试环境
}

// 账户类型
const (
	AccountTypeBook       = "ACCOUNT_BOOK"               //	机构记账簿
	AccountTypePersonal   = "PERSONAL_PAYMENT_ACCOUNT"   //	个人机构账户
	AccountTypeEnterprise = "ENTERPRISE_PAYMENT_ACCOUNT" //	企业机构账户
)

const (
	AccountLevelV1 = "V1" //一级（仅账簿支持）
	AccountLevelV2 = "V2" //二级（账簿及个人支付账户支持
	AccountLevelV3 = "V3" //三级（账簿及个人支付账户支持）
)

// 交易渠道
const (
	FlagChnlAndroid = "ANDROID" //安卓渠道
	FlagChnlIOS     = "IOS"     //苹果渠道
	FlagChnlH5      = "H5"      //手机网页渠道
	FlagChnlPC      = "PC"      //电脑网页渠道
	FlagChnlPCH5    = "PCH5"    //电脑wap渠道
)

const (
	EncryptRsa = "RSA" //国际通用RSA算法
	EncryptSM2 = "SM2" //国密算法
)

const (
	ContextTypeUboImage           = "UBO_IMAGE"           //	受益所有人文件
	ContextTypeUserImage          = "USER_IMAGE"          //用户相关影印文件
	ContextTypeJiehuibaoMaterials = "JIEHUIBAO_MATERIALS" //结汇宝证明材料
	ContextTypeSupplementCsv      = "SUPPLEMENT_CSV"      //补单对账CSV文件
	ContextTypeReceiptImage       = "RECEIPT_IMAGE"       //电子回单影印文件	电子回单影印文件
)

const (
	UserStatusActivatePending                  = "ACTIVATE_PENDING"                     //已登记或开户失败（原待激活） 是审核未通过
	UserStatusNormal                           = "NORMAL"                               //正常 是审核通过
	UserStatusActivatePendingNew               = "ACTIVATE_PENDING_NEW"                 //待激活 是待激活开户成功
	UserStatusBankCheckingAfterRemittanceValid = "BANK_CHECKING_AFTER_REMITTANCE_VALID" //打款验证完成，待银行审核
)

/*
密码场景说明：
设置密码：setting_password
修改密码：change_password
换绑卡：bind_card_password
提现密码：cashout_password
支付密码：pay_password
*/
const (
	PasswordSceneSetting = "setting_password"
	PasswordChange       = "change_password"
	PasswordBindCard     = "bind_card_password"
	PasswordCashout      = "cashout_password"
	PasswordPay          = "pay_password"
)

const (
	Occupation10 = "10" //公司员工
	Occupation20 = "20" //司机
)

const (
	CurrentStep01 = 1 //第一步 手机号验证
	CurrentStep02 = 2 //第二步 企业上传营业执照 或者 个人上传身份证
	CurrentStep03 = 3 //第三步 上传法人身份证 或者 个人申请
	CurrentStep04 = 4 //第四步 企业申请 或者 个人验证
	CurrentStep05 = 5 //第五步 企业验证
)
const (
	LinkedAcctTypeEnterprise = "BANK_ACCOUNT_CORPORATE"      //企业对公户
	LinkedAcctTypeLegalrept  = "BANK_ACCOUNT_PERSONAL_LEGAL" //法人银行卡
)
const (
	PayTypeBalance = "balance" //余额支付
)

// 异步通知地址
var (
	NotifyIndividual       = "/notify/openacct-individual-notify" //个人开户
	NotifyEnterprise       = "/notify/openacct-enterprise-notify" //企业开户
	NotifyOfflineAddFund   = "/notify/offline-add-fund-notify"    //线下加款
	NotifyPay              = "/notify/pay-notify"                 //支付结果
	NotifySubMchApply      = "/notify/sub-mch-apply"              //子商户进件申请
	NotifyWithdraw         = "/notify/withdraw-apply-notify"      //提现申请
	NotifyModifyUserInfo   = "/notify/modify-user-info"           //修改用户信息回调
	NotifyTransferMorepyee = "/notify/transfer-morepyee-notify"   //内部代发回调
	NotifyChangeRegPhone   = "/notify/change-reg-phone-notify"    //修改注册手机号
)

const (
	RelationTypeUnit   = "unit"
	RelationTypeStore  = "store"
	RelationTypeMember = "member"
)
