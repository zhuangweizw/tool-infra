package utils

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"testing"
)

func TestParseStringStartTime(t *testing.T) {
	Convey("格式化开始查询条件", t, func() {
		re := utils.ParseStringStartTime("2022-10-10")
		fmt.Println(re)
		re = utils.ParseStringStartTime("2022-10-10 12")
		fmt.Println(re)
		re = utils.ParseStringStartTime("2022-10-10 12:10")
		fmt.Println(re)
		re = utils.ParseStringStartTime("2022-10-10 12:10:00")
		fmt.Println(re)
	})
}

func TestParseStringEndTime(t *testing.T) {
	Convey("格式化结束查询条件", t, func() {
		re := utils.ParseStringEndTime("2022-10-10")
		fmt.Println(re)
		re = utils.ParseStringEndTime("2022-10-10 12")
		fmt.Println(re)
		re = utils.ParseStringEndTime("2022-10-10 12:10")
		fmt.Println(re)
		re = utils.ParseStringEndTime("2022-10-10 12:10:00")
		fmt.Println(re)
	})
}

func TestFormatDateTime(t *testing.T) {
	Convey("格式化时间", t, func() {
		re := utils.FormatDateTime("2022-10-10")
		fmt.Println(re)
		re = utils.FormatDateTime("2022-10-10 12")
		fmt.Println(re)
		re = utils.FormatDateTime("2022-10-10 12:10")
		fmt.Println(re)
		re = utils.FormatDateTime("2022-10-10 12:10:01")
		fmt.Println(re)
	})
}
