package cache

import (
	"encoding/json"
	"gitlab.richmall.com.cn/tool/infra/base"
	"time"
)

func (Cache) TableName() string {
	return "sys_cache"
}

type Cache struct {
	CacheKey string `gorm:"primary_key" json:"cache_key"` //
	Expire   uint32 `json:"expire"`                       //失效时间
	Data     string `json:"data"`                         //缓存值
}

/*
*
获取缓存
*/
func Get(key string) []byte {
	cache := Cache{}
	base.DB.Where("cache_key = ?", key).Find(&cache)
	now := uint32(time.Now().Unix())
	if cache.CacheKey == "" || (cache.Expire > 0 && cache.Expire < now) {
		return nil
	}
	return []byte(cache.Data)
}

/*
*
设定缓存
*/
func Set(key string, value interface{}, expire int64) {
	cache := Cache{}
	var t uint32
	if expire == 0 {
		t = 0
	} else {
		t = uint32(time.Now().Unix()) + uint32(expire)
	}

	base.DB.Where("cache_key = ?", key).Find(&cache)
	data, _ := json.Marshal(value)
	if cache.CacheKey == "" { //为查到缓存 新增
		cache = Cache{
			CacheKey: key,
			Expire:   t,
			Data:     string(data),
		}
		base.DB.Create(cache)
	} else { //更新
		base.DB.Model(Cache{}).Where("cache_key = ?", key).Updates(map[string]interface{}{
			"expire": t,
			"data":   string(data),
		})
	}
}

/*
*
删除缓存
*/
func Rm(key string) {
	base.DB.Where("cache_key = ?", key).Delete(&Cache{})
}

/*
*
清除过期缓存
*/
func Gc() {
	now := time.Now()
	base.DB.Where("expire < ?", now).Delete(&Cache{})
}
