package lianptest

import (
	"fmt"
	"github.com/sirupsen/logrus"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianutils"
	"testing"
)

func TestQueryUserInfo(t *testing.T) {
	Convey("查询用户信息", t, func() {
		red, err := lianlianutils.QueryUserInfo(env, oidPartner, userId)
		if err != nil {
			logrus.Errorf("查询用户信息失败;params:user_id=%+v;err:%+v", userId, err.Error())
		}
		fmt.Println(red)
	})
}
