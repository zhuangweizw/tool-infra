package utils

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"testing"
)

func TestNumTransform(t *testing.T) {
	Convey("测试大数据转换", t, func() {
		//num:=35145193208.88
		num := 93208.88
		n := utils.NumTransform(num, 3)
		fmt.Println(n)
	})
}

func TestNumberToChinese(t *testing.T) {
	Convey("测试数字转中文", t, func() {
		//num:=35145193208.88
		var num int64 = 1111
		n := utils.NumberToChinese(num)
		fmt.Println(n)
	})
}
