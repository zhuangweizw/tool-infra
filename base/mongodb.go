package base

import (
	"context"
	"fmt"
	"github.com/tietang/props/kvs"
	"gitlab.richmall.com.cn/tool/infra"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

var MongoDB *mongo.Database

type MongoStarter struct {
	infra.BaseStarter
}
type mongoConfig struct {
	Host         string
	Port         int
	Database     string
	User         string
	Password     string
	MaxOpenConns uint64
}

func (s *MongoStarter) Setup(ctx infra.StarterContext) {
	conf := ctx.Props()
	//数据库配置
	var config mongoConfig
	err := kvs.Unmarshal(conf, &config, "mongodb")
	if err != nil {
		panic(err)
	}
	c, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	uri := fmt.Sprintf("mongodb://%+v:%+v@%+v:%+v/%+v",
		config.User, config.Password, config.Host, config.Port, config.Database)
	o := options.Client().ApplyURI(uri)
	o.SetMaxPoolSize(config.MaxOpenConns)
	client, err := mongo.Connect(c, o)
	if err != nil {
		panic(err)
	}
	MongoDB = client.Database(config.Database)
}
