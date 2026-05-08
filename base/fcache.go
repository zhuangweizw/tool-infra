package base

import (
	"github.com/coocood/freecache"
	"gitlab.richmall.com.cn/tool/infra"
)

var Fcache *freecache.Cache

type FcacheStarter struct {
	infra.BaseStarter
}

// 内存缓存
func (s *FcacheStarter) Setup(ctx infra.StarterContext) {
	cacheSize := 100 * 1024 * 1024
	Fcache = freecache.NewCache(cacheSize)
}
