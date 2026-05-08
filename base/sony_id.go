package base

import (
	"errors"
	"net"

	"github.com/sirupsen/logrus"
	"github.com/sony/sonyflake"
	"gitlab.richmall.com.cn/tool/infra"
)

type SonyIdStarter struct {
	infra.BaseStarter
}
type sonyIdConfig struct {
	MachineId uint16
}

var SonyId *sonyflake.Sonyflake
var SonyIdConfig *sonyIdConfig

func (s *SonyIdStarter) Setup(ctx infra.StarterContext) {
	ipStr := ctx.Props().GetDefault("app.ip", "")
	var st sonyflake.Settings
	if ipStr == "" {
		panic(errors.New("未设定本服务ip"))
	}
	ip, err := lower16BitPrivateIP(ipStr)
	if err != nil {
		panic(err)
	}
	st.MachineID = func() (uint16, error) {
		return ip, nil
	}
	st.CheckMachineID = checkMachineID
	SonyId = sonyflake.NewSonyflake(st)
}

func checkMachineID(machineID uint16) bool {
	logrus.Infof("machineID logger. %+v", machineID)
	return true
}

func lower16BitPrivateIP(ipStr string) (uint16, error) {
	ip := net.ParseIP(ipStr).To4()
	return uint16(ip[2])<<8 + uint16(ip[3]), nil
}
