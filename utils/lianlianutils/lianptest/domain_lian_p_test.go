package lianptest

import (
	"fmt"
	"github.com/sirupsen/logrus"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianutils"
	"testing"
)

const (
	oidPartner = "2020042200284052"
	userId     = "L553055185518198785"
	env        = lianlianutils.LianEnvTest
)

func TestRegPhoneVerifyCodeApply(t *testing.T) {
	Convey("发送手机验证码", t, func() {
		regPhone := "15900707013"
		red, err := lianlianutils.RegPhoneVerifyCodeApply(env, oidPartner, userId, regPhone)
		if err != nil {
			logrus.Errorf("连连支付申请短信验证码失败;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}

func TestRegPhoneVerifyCodeVerify(t *testing.T) {
	Convey("绑定手机验证码验证", t, func() {
		regPhone := "15900707013"
		verifyCode := "229520"
		token := "02696bb2ed0ac8a7d0887673f8ccf5f3"
		red, err := lianlianutils.RegPhoneVerifyCodeVerify(env, oidPartner, userId, verifyCode, regPhone, token)
		if err != nil {
			logrus.Errorf("连连支付申请短信验证码失败;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}

func TestUploadImage(t *testing.T) {
	Convey("上传图片", t, func() {
		imagePath := "D:\\temp\\lian\\邦豪\\wu02.jpg"
		docId, err := lianlianutils.UploadImage(env, oidPartner, userId, imagePath)
		if err != nil {
			logrus.Errorf("连连支付图片上传错误;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(docId)
	})
}

func TestApplyPasswordElement(t *testing.T) {
	Convey("申请密码控件Token", t, func() {
		flagChnl := lianlianutils.FlagChnlPCH5
		txnSeqno := utils.NewSonyId()
		passwordScene := lianlianutils.PasswordBindCard
		pyeeName := ""
		amount := 0.00
		red, err := lianlianutils.OpenacctApplyPasswordElement(env, oidPartner, userId, flagChnl, txnSeqno, passwordScene, pyeeName, amount)
		if err != nil {
			logrus.Errorf("申请密码控件Token失败;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}

func TestGetRandom(t *testing.T) {
	Convey("随机密码因子获取", t, func() {
		flagChnl := lianlianutils.FlagChnlH5
		pkgName := "test"
		appName := "test"
		red, err := lianlianutils.GetRandom(lianlianutils.LianEnvProduction, oidPartner, userId, flagChnl, pkgName, appName)
		if err != nil {
			logrus.Errorf("连连支付随机密码因子获取错误;params:user_id=%+v;err:%+v", userId, err.Error())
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
