package lianptest

import (
	"fmt"
	"github.com/sirupsen/logrus"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianutils"
	"testing"
	"time"
)

func TestOpenAcctApplyEnterpriseRequest(t *testing.T) {
	Convey("企业开户", t, func() {
		txnSeqno := utils.NewSonyId()
		data := lianlianutils.OpenAcctApplyEnterpriseRequest{
			Timestamp:          utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
			OidPartner:         oidPartner,
			UserId:             userId,
			TxnSeqno:           txnSeqno,
			TxnTime:            utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
			NotifyUrl:          "http://dw127.richmall.com.cn/notify/openacct-enterprise-notify", // 交易结果异步通知接收地址，建议HTTPS协议。
			RiskItem:           nil,
			AgreeOpenAgreement: "Y",

			BasicInfo: lianlianutils.EnterpriseBasicInfo{
				RegPhone:    "15900707013",
				UserName:    "邦豪国际物流（上海）有限公司",
				IdType:      "UNIFIED_SOCIAL_CREDIT_CODE",
				IdNo:        "91310116582079416E", // 替换为真实身份证号码
				IdExp:       "99991231",           // 证件有效期。证件到期日，格式：yyyyMMdd.长期有效则设置为：99991231
				UnifiedCode: "202501190019858094",
				Address:     "上海市金山区金山卫镇海虹路189号2幢1405号库",
				RegEmail:    "30755275444@qq.com",
				Password:    "dQZaKcP9hRaQxvW/VJeD/euLsaT4i4rnN4DZDABMtljedqw3qoqHaUmgchnrlGz5r0cxoSA6AnkT5PxOXxm2U9AlbIbOheuBpBfueemS1mxUZ96GJxlL/CURbJuada2lvfPZRCOdbvoxAyH5oRvJ4kkJhvd+OS9LOdz3E08MGX2NYQLyPikS3l3aMgtzDQXMh51yHRt9hZrp4SCVEChqnbtn2g0SSLrnl+FjpTamoXvY4jE1tWcOBWJWVRFNTwWhTY2+4Eq35WjZ3meywguhHg==",
				RandomKey:   "bd7b49cf-de1b-4c08-8f65-13f51183f06c",
			},
			LinkedAcctInfo: lianlianutils.EnterpriseLinkedAcctInfo{
				LinkedAccttype:   "ENTERPRISE_BANK_ACCT",
				LinkedAcctno:     "455960219378",
				LinkedBankcode:   "01040000",
				LinkedBrbankname: "中国银行股份有限公司上海市通河路支行",
				LinkedBrbankno:   "104290040059",
				LinkedAcctname:   "邦豪国际物流（上海）有限公司",
			},
			LegalreptInfo: lianlianutils.EnterpriseLegalreptInfo{
				LegalreptName:  "吴乐天",
				LegalreptPhone: "15900707013",
				LegalreptIdno:  "150203197810100930",
				IdEmblem:       "202501190019829618",
				IdPortrait:     "202501190019880345",
				LegalreptIexp:  "20390908",
			},
			ContactsInfo: lianlianutils.EnterpriseContactsInfo{
				ContactsName:  "吴乐天",
				ContactsPhone: "15900707013",
			},
			BasicAcctInfo: lianlianutils.EnterpriseBasicAcctInfo{
				BasicacctBankcode: "01040000",
				BasicacctNo:       "455960219378",
			},
			AccountInfo: &lianlianutils.EnterpriseAccountInfo{
				AccountType: lianlianutils.AccountTypeEnterprise,
			},
		}
		red, err := lianlianutils.OpenAccountApplyEnterprise(lianlianutils.LianEnvTest, data)
		if err != nil {
			logrus.Errorf("连连支付企业开户失败;params:user_id=%+v;err:%+v", data.UserId, err.Error())
		}
		fmt.Println(red)
	})
}

// 企业开户验证
func TestOpenAcctApplyEnterpriseResponse(t *testing.T) {
	Convey("企业开户验证", t, func() {
		txnSeqno := "549269656003674113"
		token := "779acbac8ebc13a50ac01b946b7eae4d"
		verifyCode := "559827"
		password := "2l4jDIp+lyllzbS09lhRHF07vXoccKIbGB/b9ZmSrAv3lLEF3prW7D5lumxRz7VcbauKVEQ2An2LTHTqTYZSKCTOMery5UPq/Hw3BQKhwoj0AyybOWHuQUYSX89Sm5PUvdytLE/UP4IWw3LMRsvh/x7qgEcMNvT6MJdWtzOb2Nqsk2f2zgK2SOADdKae7dmke+tN55xSMM4cRf9el0gtzd7rjEbfnal9JRhjDSrJvrtgtjLzsFubzhuyiUv4uvcHI87R4b5PofLlHF4tPH6wsw=="
		randomKey := "f4e2b196-4cf8-47fc-81c8-67120df653f1"
		red, err := lianlianutils.OpenacctVerifyEnterprise(lianlianutils.LianEnvProduction, oidPartner, userId, txnSeqno, token, verifyCode, password, randomKey)
		if err != nil {
			logrus.Errorf("连连支付企业开户验证失败;params:%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}
