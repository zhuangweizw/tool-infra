package base

import (
	"github.com/aliyun/aliyun-mns-go-sdk"
	"github.com/tietang/props/kvs"
	"gitlab.richmall.com.cn/tool/infra"
)

type mnsConf struct {
	Endpoint        string `json:"endpoint"`
	AccessKeyId     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
}
type MnsStarter struct {
	infra.BaseStarter
}

var MNSClient *ali_mns.MNSClient
var QueueMap *map[string]ali_mns.AliMNSQueue

func (s *MnsStarter) Setup(ctx infra.StarterContext) {
	conf := ctx.Props()
	//数据库配置
	var mnsConf mnsConf
	err := kvs.Unmarshal(conf, &mnsConf, "aliyun")
	if err != nil {
		panic(err)
	}
	client := ali_mns.NewAliMNSClient(mnsConf.Endpoint, mnsConf.AccessKeyId, mnsConf.AccessKeySecret)
	MNSClient = &client
	queueMap := make(map[string]ali_mns.AliMNSQueue)
	QueueMap = &queueMap
}
