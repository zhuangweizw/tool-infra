package utils

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"testing"
)

func TestInStringArray(t *testing.T) {
	Convey("测试数组元素判断", t, func() {
		target := "day1"
		var strArray = []string{"test", "you", "day", "bread", "moon"}
		re := utils.InStringArray(target, &strArray, true)
		if re {
			fmt.Println("查询到元素:", target)
		} else {
			fmt.Println("未查询到元素:", target)
		}
	})
}
