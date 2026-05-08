package wecom

//企业微信启动器数据库
import (
	"context"
	"encoding/json"
	"gitlab.richmall.com.cn/tool/infra/cache"
	"gitlab.richmall.com.cn/tool/infra/wecom/apis"
	"time"
)

var ctx = context.Background()

// 实现企微 access_token 的 数据库 存取方案
type DcsTokenByDb struct{}

func (DcsTokenByDb) Get(cacheKey string) apis.TokenInfo {
	var tokenInfo apis.TokenInfo
	result := cache.Get(cacheKey)
	if result != nil {
		_ = json.Unmarshal(result, &tokenInfo)
	}
	return tokenInfo
}

func (DcsTokenByDb) Set(cacheKey string, tokenInfo apis.TokenInfo, ttl time.Duration) error {
	expire := int64(time.Hour * 2 / 1e9)
	cache.Set(cacheKey, tokenInfo, expire)
	return nil
}

func (DcsTokenByDb) Del(cacheKey string) error {
	cache.Rm(cacheKey)
	return nil
}

func (DcsTokenByDb) Lock(cacheKey string, ttl time.Duration) bool {
	return true
}

func (DcsTokenByDb) Unlock(cacheKey string) error {
	return nil
}

type DcsAppSuiteTicketByDb struct{}

func (DcsAppSuiteTicketByDb) Get(cacheKey string) string {
	var suiteTicket string
	result := cache.Get(cacheKey)
	if result != nil {
		_ = json.Unmarshal(result, &suiteTicket)
	}
	return suiteTicket
}

func (DcsAppSuiteTicketByDb) Set(cacheKey, suiteTicket string, ttl time.Duration) {
	cache.Set(cacheKey, suiteTicket, int64(ttl))
}
