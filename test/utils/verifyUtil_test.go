package utils

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"testing"
)

func TestVerifyPhone(t *testing.T) {
	Convey("测试验证手机号", t, func() {
		re := utils.VerifyPhone("15501500260")
		So(re, ShouldBeTrue)
		re = utils.VerifyPhone("1550150026")
		So(re, ShouldBeFalse)
		re = utils.VerifyPhone("1550150026a")
		So(re, ShouldBeFalse)
	})
}

func TestVerifyEmail(t *testing.T) {
	Convey("测试验证邮箱", t, func() {
		email := "zhangshan163.com"
		test := utils.VerifyEmail(email)
		fmt.Println(test)
	})
}
