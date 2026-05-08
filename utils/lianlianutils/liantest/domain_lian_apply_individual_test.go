package liantest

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
				UserName:   "xx",
				IdType:     "ID_CARD",
				IdNo:       "xxx",      // 替换为真实身份证号码
				IdExp:      "20381110", // 证件有效期。证件到期日，格式：yyyyMMdd.长期有效则设置为：99991231
				Address:    "江苏省苏州市姑苏区",
				Occupation: "10",                 //职业。职业列表 10公司员工
				IdEmblem:   "202412080007100002", // 身份证国徽面原件照片, 传入文件上传接口获得的doc_id。
				IdPortrait: "202412080007100005", // 身份证人像面原件照片, 传入文件上传接口获得的doc_id。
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
		red, err := lianlianutils.OpenacctApplyIndividual(lianlianutils.LianEnvTest, data)
		if err != nil {
			logrus.Errorf("连连支付个人开户失败;params:user_id=%+v;err:%+v", data.UserId, err.Error())
		}
		fmt.Println("交易号:", txnSeqno)
		fmt.Println(red)
	})
}

// 个人开户验证
func TestOpenAcctApplyIndividualResponse(t *testing.T) {
	Convey("个人开户验证", t, func() {
		txnSeqno := "549146172422356993"            //交易流水号
		token := "735d14f918f44f963a22932ef12a5dd6" //开户申请获取的token
		verifyCode := "498346"                      //预留手机号发送的验证码
		password := "/T5eK2yD2HJT2XzyqpwfWToKjInnYrMgrVsC8XqpBP9MtA9Kw6GSPF8fzlFGMszl2N60qBnC5JMGznNxSQm3ns9a+YZZ5YHHdLHe0dl9aC8kh30r1P/gBLOwEJHXV5+q5VL8imRcAC54AOlrlSP0bw8KiZFtabC88gqrU/FFwl0ghuFCysYK+kQsoY7frf6authprPLSgJqs+2kNgC+QqAuRgEsk70HVVYd+xEzzcr5bBJjvE+sWUeTp5tlXiKgt74J6K+bLsoXGgDYc3uAtpBGNo6YrP0joJ9LSbmkJzmzaq6YAcB6F5+gVXq03WvxVNl4OfM+j+zaEM3WF0jmT2zpUvHBvF5DKsrYoRooH27w="
		randomKey := "7c1c6b7e-a414-4cea-bfbe-d24bb0ae6ebf" //随机因子密码
		red, err := lianlianutils.OpenacctVerifyIndividual(lianlianutils.LianEnvTest, oidPartner, userId, txnSeqno, token, verifyCode, password, randomKey)
		if err != nil {
			logrus.Errorf("连连支付个人开户验证失败;params:%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}
