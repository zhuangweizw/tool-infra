package utils

import (
	"fmt"
	"github.com/smartystreets/assertions/should"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"testing"
)

func TestRandomSmsVerify(t *testing.T) {
	Convey("测试验证手机号", t, func() {
		re := utils.RandomSmsVerify(6)
		So(re, should.NotBeEmpty)
	})
}

func TestMd5V(t *testing.T) {
	Convey("测试验证Md5", t, func() {
		re := utils.Md5V("123456")
		re = utils.Md5V(re + "rr6d6bettf")
		fmt.Println(re)
	})
}
