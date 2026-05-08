package utils

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"testing"
)

func TestStructCopy(t *testing.T) {
	Convey("复制结构体", t, func() {
		a := struct {
			Id     int
			Name   string
			Weight int
			a      int
		}{100, "Dog", 200, 9}
		b := struct {
			Id   int
			Name string
			Desc string
			b    int
		}{}
		_ = utils.StructFieldCopy(&a, &b)
		fmt.Println(a)
		fmt.Println(b)
	})
}
