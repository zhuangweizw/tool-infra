package base

import (
	"github.com/go-redsync/redsync"
	"github.com/gomodule/redigo/redis"
	"github.com/tietang/props/kvs"
	"gitlab.richmall.com.cn/tool/infra"
	"time"
)

var Rsync *redsync.Redsync

type RedisConfig struct {
	MaxIdle   int
	MaxActive int
	Addr      string
	Password  string
}
type RsyncStarter struct {
	infra.BaseStarter
}

func (s *RsyncStarter) Setup(ctx infra.StarterContext) {
	conf := ctx.Props()
	//数据库配置
	var redisConfig RedisConfig
	err := kvs.Unmarshal(conf, &redisConfig, "redis")
	if err != nil {
		panic(err)
	}
	pool := &redis.Pool{
		MaxIdle:     redisConfig.MaxIdle,
		MaxActive:   redisConfig.MaxActive,
		IdleTimeout: 20 * time.Second,
		Dial: func() (conn redis.Conn, e error) {
			c, err := redis.Dial("tcp", redisConfig.Addr)
			if err != nil {
				return nil, err
			}
			if redisConfig.Password != "" { //有密码
				if _, err := c.Do("AUTH", redisConfig.Password); err != nil {
					c.Close()
					return nil, err
				}
			}
			return c, nil
		},
	}
	Rsync = redsync.New([]redsync.Pool{pool})
}
