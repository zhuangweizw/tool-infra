package base

import (
	"fmt"
	"gitlab.richmall.com.cn/tool/infra"
	"gitlab.richmall.com.cn/tool/infra/pinyin"
)

type PinYinStarter struct {
	infra.BaseStarter
}

// 内存缓存
func (s *PinYinStarter) Setup(ctx infra.StarterContext) {
	pinYinPath := fmt.Sprint(GetPathSetting().Static, "pinyin/pinyin.txt")
	pinyin.LoadingPYFileName(pinYinPath) //这里是字典文件路径程序启动调用一次，载入缓存
}
