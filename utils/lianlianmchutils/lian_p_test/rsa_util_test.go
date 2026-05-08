package lian_p_test

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianmchutils"
	"testing"
)

func TestSign(t *testing.T) {
	Convey("签名测试", t, func() {
		lianlianmchutils.Sdk.Init([]byte(merchantPublicKeyStr), []byte(merchantPrivateKeyStr), []byte(lianPublicKeyStr))
		data := "123456"
		sign, err := lianlianmchutils.Sign(env, data)
		ShouldAlmostEqual(err)
		So(sign, ShouldNotBeEmpty)
		re := lianlianmchutils.VerifySign(env, data, sign)
		fmt.Println(re)
	})
}
