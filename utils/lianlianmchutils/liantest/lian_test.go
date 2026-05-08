package liantest

import (
	"fmt"
	"github.com/sirupsen/logrus"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianmchutils"
	"testing"
	"time"
)

func Init() {
	//infra.Register(&base.SonyIdStarter{})
	lianlianmchutils.Sdk.Init(nil, []byte(merchantPrivateKeyStr), []byte(lianPublicKeyStr))
}

const lianPublicKeyStr = `-----BEGIN PUBLIC KEY-----
MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQCSS/DiwdCf/aZsxxcacDnooGph3d2JOj5GXWi+
q3gznZauZjkNP8SKl3J2liP0O6rU/Y/29+IUe+GTMhMOFJuZm1htAtKiu5ekW0GlBMWxf4FPkYlQ
kPE0FtaoMP3gYfh+OwI+fIRrpW3ySn3mScnc6Z700nU/VYrRkfcSCbSnRwIDAQAB
-----END PUBLIC KEY-----`
const merchantPrivateKeyStr = `-----BEGIN RSA PRIVATE KEY-----
MIICXQIBAAKBgQDopTeLUex6TWL0ga2vw83m3pqAIhrRnmsWvqnm8fztmAHVBTyP
sUyk19hE8qksxn28V6Zkmse7VznaGt7smhZ4SkRkby3atZE0k7u6ubOoE68sVR9p
utj8vD8NLCnLrldAsbcZK8VMxkDfkEsX/k8jQL+a2Iv2sr7A4FnQd3EamwIDAQAB
AoGBAI9Nnf46k3DulELKUmOPOBi7C+5bk6uFaq+S+HMiokr0NES0Og7FBtIPhs9J
rj2/cpn+X6de1CMo4qDfpmuVqrp3BxpuhJSLkb9o2Gxjp5fatnDMjbAGQokln0fv
qKfulGW86aDQ4mM3imzVM+i9XyY8wredsP0W5A53CXdplQ0ZAkEA/1M90J61nwnl
pgW7AGVaDOe59NZO4ci1pgzGKCofL58yo61knA5GkOqhk2z1S98dBAaMYG/7Jp0+
vwOV8gfW7wJBAOlCoT9Si4vyJmixVIC7xL5m1K6c2NiNfo4HbKI/QZuGvCvikTrJ
zQCL0bCjYCT1neuLrkJ7VBTypHMnwVdTFxUCQQCRrNzH+sWFSBBO+VYIk8sdMdlX
aC75g5qgcwlcQSwp75rk6DlPEJYSeMxXYQNTlqjncxUEsN+K2IzETzduMCrhAkBK
qWIVc6VpAPQcVI5YukFKNH3k+h1Ki1ezvFqgQCEO1/yJC3cy2v78KsTOhiyzB88p
Ysc/TlxmbBgJJ/NxsQ3VAkAPfqUDorWNFq2p1B3mRSlgB2bM0o7W3usAwHYinVwn
4oNP6zncQDgwm0K0LOz2MtXnfA7lUJRz8ERraJFRhwE1
-----END RSA PRIVATE KEY-----`
const outUserNo = "test006"
const notifyUrl = "http://www.baidu.com"
const env = "test"
const oidPartner = "402501070000101000"
const spNo = "602303290000064192"

func TestRegPhoneVerifyCodeApply(t *testing.T) {
	Convey("绑定手机验证码验证", t, func() {
		lianlianmchutils.Sdk.Init(nil, []byte(merchantPrivateKeyStr), []byte(lianPublicKeyStr))
		regPhone := lianlianmchutils.PublicEncrypt(env, "15501500260")
		red, err := lianlianmchutils.RegphoneApply(env, oidPartner, oidPartner, spNo, &lianlianmchutils.RegphoneApplyRequest{
			MchID:    oidPartner,
			RegPhone: regPhone,
			UserID:   outUserNo,
		})
		if err != nil {
			logrus.Errorf("连连支付申请短信验证码失败;params:out_user_no=%+v;err:%+v", outUserNo, err.Error())
		}
		fmt.Println(red)
	})
}

func TestUploadImage(t *testing.T) {
	Convey("上传文件", t, func() {
		lianlianmchutils.Sdk.Init(nil, []byte(merchantPrivateKeyStr), []byte(lianPublicKeyStr))
		_, err := lianlianmchutils.UploadImage(env, oidPartner, oidPartner, spNo, outUserNo, "", "C:\\Users\\frodo\\Pictures\\Saved Pictures\\tb.1.14a5021e.jpg")
		if err != nil {
			logrus.Errorf("连连支付上传文件失败;params:out_user_no=%+v;err:%+v", outUserNo, err.Error())
		}

	})
}

func TestWithdrawalApply(t *testing.T) {
	Convey("提现申请", t, func() {
		Init()
		var data = &lianlianmchutils.WithDrawApplyRequest{
			CheckFlag:   "N",
			FeeAmount:   0,
			MchID:       oidPartner,
			NotifyURL:   "www.baidu.com",
			OrderAmount: 999.99,
			OrderInfo:   "订单交易",
			PayExpire:   360,
			PayTimeType: "TRANS_THIS_TIME",
			PayeeInfo: &lianlianmchutils.PayeeInfo{
				LinkedAcctno: "6217876101011732618",
				Postscript:   "小额交易",
			},
			PayerInfo: &lianlianmchutils.PayerInfo{
				PAPAgreeNo:    "",
				Password:      "",
				PayerAccttype: "USEROWN",
				PayerID:       "L699804866406884909",
				PayerType:     "USER",
				RandomKey:     "",
			},
			RiskInfo: "",
			SubMchid: "",
			TxnSeqno: "xc12184028",
			TxnTime:  utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		}
		red, err := lianlianmchutils.WithdrawalApply(env, oidPartner, oidPartner, spNo, data)
		if err != nil {
			logrus.Errorf("连连支付提现申请失败;params:out_user_no=%+v;err:%+v", outUserNo, err.Error())
		}
		fmt.Println(red)
	})
}

func TestWithdrawalQuery(t *testing.T) {
	Convey("提现查询", t, func() {
		Init()
		//var data = &lianlianmchutils.WithDrawQueryRequest{
		//	MchID:    oidPartner,
		//	TxnSeqno: "xc12184028",
		//	TxnTime:  utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		//}
		//red, err := lianlianmchutils.WithdrawalQuery(env, oidPartner, oidPartner, spNo, data)
		//if err != nil {
		//	logrus.Errorf("连连支付提现查询失败;params:out_user_no=%+v;err:%+v", outUserNo, err.Error())
		//}
		//fmt.Println(red)
	})
}

func TestCreatePay(t *testing.T) {
	Convey("创建支付", t, func() {
		Init()
		var data = &lianlianmchutils.CreatePayRequest{
			BusiType:       "100001",
			GoodsInfo:      []lianlianmchutils.GoodsInfo{{GoodsID: "007"}},
			MchID:          oidPartner,
			NotifyURL:      "www.baidu.com",
			OrderAmount:    "0.01",
			OrderInfo:      "测试支付",
			PayExpire:      360,
			PayMethodInfos: []lianlianmchutils.PayMethodInfo{{PayType: "WECHAT_APP"}},
			RiskInfo:       lianlianmchutils.RiskInfo{IPAddr: ""},
			RiskItem:       "",
			SecuredFlag:    false,
			TxnSeqno:       "xc12184028",
			TxnTime:        utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
			UserID:         outUserNo,
		}
		red, err := lianlianmchutils.CreatePayBill(env, oidPartner, oidPartner, spNo, data)
		if err != nil {
			logrus.Errorf("连连支付创建支付失败;params:out_user_no=%+v;err:%+v", outUserNo, err.Error())
		}
		fmt.Println(red)
	})
}

func TestSecuredConfirm(t *testing.T) {
	Convey("担保确认", t, func() {
		Init()
		var data = &lianlianmchutils.SecuredConfirmRequest{
			ConfirmOrderInfo: lianlianmchutils.ConfirmOrderInfo{
				ConfirmMode:  "ALL",
				CouponAmount: 0,
				OrderAmount:  0.01,
				TxnSeqno:     "000001",
				TxnTime:      utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
			},
			MchID: oidPartner,
			OriginalOrderInfo: lianlianmchutils.OriginalOrderInfo{
				OrderAmount: 0.01,
				TxnSeqno:    "00001",
			},
			PayeeInfo: []lianlianmchutils.SecuredPayeeInfo{{
				PayeeAmount: 0.01,
				PayeeID:     "",
			},
			},
			UserID: "",
		}
		red, err := lianlianmchutils.SecuredConfirm(env, oidPartner, oidPartner, spNo, data)
		if err != nil {
			logrus.Errorf("连连支付创建支付失败;params:out_user_no=%+v;err:%+v", outUserNo, err.Error())
		}
		fmt.Println(red)
	})
}
