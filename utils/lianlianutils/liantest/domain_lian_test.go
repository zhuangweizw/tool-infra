package liantest

import (
	"encoding/json"
	"fmt"
	"github.com/sirupsen/logrus"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianutils"
	"testing"
	"time"
)

const (
	oidPartner       = "2020042200284052"
	userId           = "467774183053459452"
	env              = lianlianutils.LianEnvTest
	lianPublicKeyStr = `-----BEGIN PUBLIC KEY-----
MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQCSS/DiwdCf/aZsxxcacDnooGph3d2JOj5GXWi+
q3gznZauZjkNP8SKl3J2liP0O6rU/Y/29+IUe+GTMhMOFJuZm1htAtKiu5ekW0GlBMWxf4FPkYlQ
kPE0FtaoMP3gYfh+OwI+fIRrpW3ySn3mScnc6Z700nU/VYrRkfcSCbSnRwIDAQAB
-----END PUBLIC KEY-----`
	merchantPrivateKeyStr = `-----BEGIN RSA PRIVATE KEY-----
MIICXAIBAAKBgQDw/pmpStlt1CV31+azu/YEVGy3vpMArJMO1cxE1wOEH/+VVpT8
Tm9ekpX5ZBOM8iJ4RsHoY1E71z73mzbWSSaSkvkP+6FsOoTENXCAvfQ1plejq47c
+tU5ouQP+EJ2KlJthkUnH658iC0MPf6opJL8o6NKT7CDE9q4Zrt9S0skjQIDAQAB
AoGBAKJGrm3iqtpbugci6IQqkxSDTNnFh/MyQawBpxTLu+BiM5X5wUTMBA4oorhV
/Rwxh6h57ORwzCiBXjMY3yoYA9Hsad0tOsaUm5pCG71izPsQZe9P/kixu8M7WeCr
XSruz0dusSYbeszPyg66L7kcxWDQemW8jtzMvQiV2mUuhlP5AkEA/v8LH9DOwcqf
rD88t0hJ/JGrRaKVTs/KBEgQbkjTV5da4Mln4FVwVCkQwLrPKGvzYcds1jaqbnIa
x3qz6eTHBwJBAPHxconVuJzJC98eFC0Jm7GQarDRF6Cr93ww7x1kZY19ABJXpfl2
lbsa7aWIg8cKhUjNLPdpwgY9mV7eDvndnssCQEuZhczK9WGTFz/UB8Y3EmhlL6gX
ibix9izKyMRJpw7i+riGPdvOuNzax/K778sGJkQpAeWIk4LnJXVatZh0kWUCQGJ8
vPlq7Km2FYUPw3rJ7H0NosCzfQDEwAvoB45ZbhV4iuzsjP3NzgnKXm8B8VK276bB
DsrwXDEaJjK+Bi6kjp0CQHAyqF6ZGBRmpHo5+i0I+exAbTIH1TWrU4qQZ0MT2hzB
hjvVfUs3nW5IDYNDQUs7DbGripxTsvshcBan+qBh5tA=
-----END RSA PRIVATE KEY-----`
)

func initKey() {
	lianlianutils.Sdk.Init(nil, []byte(merchantPrivateKeyStr), []byte(lianPublicKeyStr))
}

func TestRegPhoneVerifyCodeApply(t *testing.T) {
	Convey("绑定手机验证码验证", t, func() {
		regPhone := "17712689482"
		red, err := lianlianutils.RegPhoneVerifyCodeApply(env, oidPartner, userId, regPhone)
		if err != nil {
			logrus.Errorf("连连支付申请短信验证码失败;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}

func TestRegPhoneVerifyCodeVerify(t *testing.T) {
	Convey("绑定手机验证码验证", t, func() {
		regPhone := "17712689482"
		verifyCode := "59452"
		token := "b08f4c1cb25da55a2bb18eb3e4156bce"
		red, err := lianlianutils.RegPhoneVerifyCodeVerify(env, oidPartner, userId, verifyCode, regPhone, token)
		if err != nil {
			logrus.Errorf("连连支付申请短信验证码失败;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}

func TestLianLianSign(t *testing.T) {
	Convey("签名", t, func() {
		//LianLianSign()
		fmt.Println("测试")
	})
}

func TestUploadImage(t *testing.T) {
	Convey("上传图片", t, func() {
		imagePath := "D:\\temp\\lian\\dw2.png"
		docId, err := lianlianutils.UploadImage(env, oidPartner, userId, imagePath)
		if err != nil {
			logrus.Errorf("连连支付图片上传错误;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(docId)
	})
}

func TestGetRandom(t *testing.T) {
	Convey("随机密码因子获取", t, func() {
		flagChnl := lianlianutils.FlagChnlPC
		pkgName := "test"
		appName := "test"
		red, err := lianlianutils.GetRandom(env, oidPartner, userId, flagChnl, pkgName, appName)
		if err != nil {
			logrus.Errorf("连连支付随机密码因子获取错误;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}

func TestApplyPasswordElement(t *testing.T) {
	initKey()
	Convey("申请密码控件Token", t, func() {
		flagChnl := lianlianutils.FlagChnlPCH5
		txnSeqno := fmt.Sprint("test", time.Now().Unix())
		fmt.Println("TxnSeqno:", txnSeqno)
		passwordScene := lianlianutils.PasswordPay
		pyeeName := "收款方"
		amount := 1.00
		red, err := lianlianutils.OpenacctApplyPasswordElement(env, oidPartner, "L557540644126457857", flagChnl, txnSeqno, passwordScene, pyeeName, amount)
		if err != nil {
			logrus.Errorf("申请密码控件Token失败;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}

func TestQueryCnapscode(t *testing.T) {
	Convey("大额行号查询", t, func() {
		bankCode := "01040000"
		brabankName := "中国银行股份有限公司上海市通河路支行"
		cityCode := "310000"
		red, err := lianlianutils.QueryCnapscode(env, oidPartner, bankCode, brabankName, cityCode)
		if err != nil {
			logrus.Errorf("大额行号查询失败;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}

func TestTradecreateRequest(t *testing.T) {
	Convey("统一创单", t, func() {
		payeeList := make([]lianlianutils.PayeeInfo, 0)
		payeeList = append(payeeList, lianlianutils.PayeeInfo{
			PayeeId:       oidPartner,
			PayeeType:     "MERCHANT",
			PayeeAmount:   1000.08,
			PayeeAccttype: "MCHOWN",
		})
		data := lianlianutils.TradecreateRequest{
			Timestamp:  utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
			OidPartner: oidPartner,
			TxnType:    "GENERAL_CONSUME", //①请求统一支付创单接口,txn_type选择普通消费类型，user_type上传REGISTERED（注册用户）；
			OrderInfo: lianlianutils.OrderInfo{
				TxnSeqno:    utils.NewSonyId(),
				TxnTime:     utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
				TotalAmount: 1000.08,
			},
			PayeeInfo: payeeList,
		}

		lianlianutils.TradeCreate(env, data)
	})
}

func TestPaymentBalanceRequest(t *testing.T) {
	Convey("余额支付", t, func() {
		//风险控制参数
		riskParams := lianlianutils.RiskItemParams{
			FrmsClientChnl: "10",        //业务来源。0:商户代扣模式 10:APP 13:PC 16:H5 18:IVR
			FrmsIpAddr:     "127.0.0.1", //用户交易请求IP，frms_client_chnl=0可不传
			UserAuthFlag:   "1",         //该字段指开通API的商户，用户有无勾选连连支付服务协议。（商户接入微信扫码支付时，该字段无需传输）
			RepayAuthFlag:  "",          //协议代扣场景必传，该字段指开通代扣功能的商户，用户是否有授权商户委托第三方支付扣款，且协议在有效期内
		}
		riskItemJSON, _ := json.Marshal(riskParams)
		riskItemStr := string(riskItemJSON)
		data := lianlianutils.PaymentBalanceRequest{
			Timestamp:   utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
			OidPartner:  oidPartner,
			TxnSeqno:    "549699204960747521",
			TotalAmount: 1000.08,
			RiskItem:    riskItemStr, //风险控制参数
			PayerInfo: lianlianutils.PayerInfo{
				UserId:    "000001",
				Password:  "123456",
				RandomKey: "123456",
			},
		}
		lianlianutils.PaymentBalance(env, data)
	})
}
