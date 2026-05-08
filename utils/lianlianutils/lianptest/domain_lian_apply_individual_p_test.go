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

// 个人开户
func TestOpenAcctApplyIndividualRequest(t *testing.T) {
	Convey("个人开户", t, func() {
		txnSeqno := utils.NewSonyId()
		data := lianlianutils.ReqOpenAcctApplyIndividual{
			Timestamp:          utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
			OidPartner:         oidPartner,                                                     // 商户号
			UserId:             userId,                                                         // 用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户。由商户自定义。
			TxnSeqno:           txnSeqno,                                                       // 商户系统唯一交易流水号。由商户自定义。
			TxnTime:            utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),             //商户系统交易时间。	格式：yyyyMMddHHmmss
			NotifyUrl:          "http://dw127.richmall.com.cn/notify/openacctIndividualNotify", // 交易结果异步通知接收地址，建议HTTPS协议。
			AgreeOpenAgreement: "Y",                                                            // 同意开通协议，Y/N。

			BasicInfo: lianlianutils.BasicInfo{
				RegPhone:   "xxx",
				UserName:   "xxx",
				IdType:     "ID_CARD",
				IdNo:       "xxx", // 替换为真实身份证号码
				IdExp:      "xxx", // 证件有效期。证件到期日，格式：yyyyMMdd.长期有效则设置为：99991231
				Address:    "江苏省苏州市姑苏区",
				Occupation: "10",                 //职业。职业列表 10公司员工
				IdEmblem:   "202501100019711028", // 身份证国徽面原件照片, 传入文件上传接口获得的doc_id。
				IdPortrait: "202501100019720421", // 身份证人像面原件照片, 传入文件上传接口获得的doc_id。
			},
			AccountInfo: lianlianutils.AccountInfo{
				AccountType:      lianlianutils.AccountTypePersonal,
				AccountNeedLevel: lianlianutils.AccountLevelV3,
			},
			LinkedAcctInfo: lianlianutils.LinkedAcctInfo{
				LinkedAcctno: "xxx",
				LinkedPhone:  "xxx",
			},
		}
		red, err := lianlianutils.OpenacctApplyIndividual(lianlianutils.LianEnvProduction, data)
		if err != nil {
			logrus.Errorf("连连支付个人开户失败;params:user_id=%+v;err:%+v", data.UserId, err.Error())
		}
		fmt.Println(red)
	})
}

// 个人开户验证
func TestOpenAcctApplyIndividualResponse(t *testing.T) {
	Convey("个人开户验证", t, func() {
		txnSeqno := "549269656003674113"
		token := "779acbac8ebc13a50ac01b946b7eae4d"
		verifyCode := "559827"
		password := "2l4jDIp+lyllzbS09lhRHF07vXoccKIbGB/b9ZmSrAv3lLEF3prW7D5lumxRz7VcbauKVEQ2An2LTHTqTYZSKCTOMery5UPq/Hw3BQKhwoj0AyybOWHuQUYSX89Sm5PUvdytLE/UP4IWw3LMRsvh/x7qgEcMNvT6MJdWtzOb2Nqsk2f2zgK2SOADdKae7dmke+tN55xSMM4cRf9el0gtzd7rjEbfnal9JRhjDSrJvrtgtjLzsFubzhuyiUv4uvcHI87R4b5PofLlHF4tPH6wsw=="
		randomKey := "f4e2b196-4cf8-47fc-81c8-67120df653f1"
		red, err := lianlianutils.OpenacctVerifyIndividual(lianlianutils.LianEnvProduction, oidPartner, userId, txnSeqno, token, verifyCode, password, randomKey)
		if err != nil {
			logrus.Errorf("连连支付个人开户验证失败;params:%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}
