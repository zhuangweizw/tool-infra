package utils

import (
	"fmt"
	"time"
)

type Live struct {
	AppId     int
	SecretKey string
	Expire    int
	Domain    string //播放域名，自有已备案且 CNAME 配置成功的播放域名。
	AppName   string //直播的应用名称，用于区分直播流媒体文件存放路径，默认为 live，可自定义。
	StreaName string //自定义的流名称，每路直播流的唯一标识符，推荐用随机数字或数字与字母组合。
	PusherKey string //推流防盗链密钥
	PlayerKey string //播放防盗链密钥
}

type LivePusher struct {
	Rtmp string `json:"rtmp"`
}

func (live *Live) BuildLivePusher() (liverPusher *LivePusher) {
	var (
		txSecret    string //鉴权key
		txTime      string //16进制时间
	)

	d, _ := time.ParseDuration("24h")                    //默认24小时过期
	txTime = fmt.Sprintf("%X", time.Now().Add(d).Unix()) //转成16进制
	txSecret = Md5V(live.PusherKey + live.StreaName + txTime)

	liverPusher.Rtmp = fmt.Sprintf("rtmp://%v/%v/%v?txSecret=%v&txTime=%v", live.Domain, live.AppName, live.StreaName, txSecret, txTime)

	return
}

type LivePlayer struct {
	Rtmp string `json:"rtmp"`
	Flv  string `json:"flv"`
	Hls  string `json:"hls"`
}

func (live *Live) BuildLivePlayer() (livePlayer *LivePlayer) {
	var (
		txSecret    string //鉴权key
		txTime      string //16进制时间
	)

	d, _ := time.ParseDuration("24h")                    //默认24小时过期
	txTime = fmt.Sprintf("%X", time.Now().Add(d).Unix()) //转成16进制
	txSecret = Md5V(live.PlayerKey + live.StreaName + txTime)

	livePlayer.Flv = fmt.Sprintf("https://%v/%v/%v.flv?txSecret=%v&txTime=%v", live.Domain, live.AppName, live.StreaName, txSecret, txTime)
	livePlayer.Rtmp = fmt.Sprintf("rtmp://%v/%v/%v?txSecret=%v&txTime=%v", live.Domain, live.AppName, live.StreaName, txSecret, txTime)
	livePlayer.Hls = fmt.Sprintf("https://%v/%v/%v.m3u8?txSecret=%v&txTime=%v", live.Domain, live.AppName, live.StreaName, txSecret, txTime)

	return
}