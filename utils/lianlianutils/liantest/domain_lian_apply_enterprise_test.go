package liantest

import (
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianutils"
	"testing"
	"time"
)

// 企业开户
func TestOpenAcctApplyEnterpriseRequest(t *testing.T) {
	Convey("企业开户", t, func() {
		data := lianlianutils.OpenAcctApplyEnterpriseRequest{
			Timestamp:          utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
			OidPartner:         oidPartner,
			UserId:             userId,
			TxnSeqno:           utils.NewSonyId(),
			TxnTime:            utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
			NotifyUrl:          "https://your.notify.url",
			RiskItem:           nil,
			AgreeOpenAgreement: "Y",

			BasicInfo: lianlianutils.EnterpriseBasicInfo{
				RegPhone:    "17601475047",
				UserName:    "示例企业名称",
				IdType:      "UNIFIED_SOCIAL_CREDIT_CODE",
				IdNo:        "32102319910116601X", // 替换为真实身份证号码
				IdExp:       "20370708",           // 证件有效期。证件到期日，格式：yyyyMMdd.长期有效则设置为：99991231
				UnifiedCode: "doc_id_for_unified_code",
				Address:     "北京市朝阳区XX街道XX号",
				RegEmail:    "30755275444@qq.com",
				//Password:    "password123",
				//RandomKey:   "random_key_value",
			},
			LinkedAcctInfo: lianlianutils.EnterpriseLinkedAcctInfo{
				//LinkedAccttype: "ENTERPRISE_BANK_ACCT",
				LinkedAcctno: "6225910000000000000",
				//LinkedBankcode: "01030000",
				//LinkedBrbankno: "010300001234",
				//LinkedAcctname: "示例企业名称",
			},
			LegalreptInfo: lianlianutils.EnterpriseLegalreptInfo{
				LegalreptName:  "张三",
				LegalreptPhone: "17601475047",
				LegalreptIdno:  "4223020000000000000",
				IdEmblem:       "doc_id_for_legalrept_id_emblem",
				IdPortrait:     "doc_id_for_legalrept_id_portrait",
				LegalreptIexp:  "20251231",
			},
			ContactsInfo: lianlianutils.EnterpriseContactsInfo{
				ContactsName:  "李四",
				ContactsPhone: "17601475048",
			},
			BasicAcctInfo: lianlianutils.EnterpriseBasicAcctInfo{
				BasicacctBankcode: "01030000",
				BasicacctNo:       "19-2903020xxxxxxx",
			},
			AccountInfo: &lianlianutils.EnterpriseAccountInfo{
				AccountType: "enterprise_account",
			},
		}
		lianlianutils.OpenAccountApplyEnterprise(env, data)
	})
}
