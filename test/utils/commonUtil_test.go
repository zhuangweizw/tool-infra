package utils

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"testing"
)

func TestNewXid(t *testing.T) {
	Convey("测试Xid", t, func() {
		id := utils.NewXid()
		fmt.Println(id)
	})
}

func TestPrivateIPv4(t *testing.T) {
	Convey("测试获取私有ip", t, func() {
		ip, _ := utils.PrivateIPv4()
		fmt.Println(ip)
	})
}
