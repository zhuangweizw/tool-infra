package macutils

import (
	"github.com/sirupsen/logrus"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"net"
	"strings"
)

func GetMacAddr() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		logrus.Errorf("获取mac地址;params:;err:%+v", err)
		return ""
	}
	mac := ""
	for _, inter := range interfaces {
		macAddr := inter.HardwareAddr.String() //获取本机MAC地址
		if len(macAddr) > 0 {
			mac = macAddr
			break
		}
	}
	return mac
}

func GetObjId() string {
	macAddr := GetMacAddr()
	if macAddr == "" {
		return ""
	} else {
		return strings.ToUpper(utils.Md5V(macAddr))
	}
}
