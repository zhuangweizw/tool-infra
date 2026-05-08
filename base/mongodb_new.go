package base

import (
	"context"
	"fmt"
	"github.com/sirupsen/logrus"
	"gitlab.richmall.com.cn/tool/infra"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
)

type MongodbStarterNew struct {
	infra.BaseStarter
}

var (
	GMongoClient *mongo.Client
)

func (s *MongodbStarterNew) Start(ctx infra.StarterContext) {
	var (
		errMessage string
	)
	uri := ctx.Props().GetDefault("mongodb.uri", "")
	if uri == "" {
		errMessage = "未在config.ini中查询到mongodb的相关配置，请检查!"
		logrus.Infof(errMessage)
		fmt.Println(errMessage)
		return
	}
	clientOptions := options.Client().ApplyURI(uri)
	clientOptions.SetLocalThreshold(3 * time.Second)
	c, err := mongo.Connect(context.Background(), clientOptions)
	if err != nil {
		errMessage = "mongodb连接失败!"
		logrus.Infof(errMessage)
		fmt.Println(errMessage)
		return
	}
	err = c.Ping(context.Background(), nil)
	if err != nil {
		errMessage = "mongodb连接错误，请检查mongodb的ip、账号、密码等信息是否有效!"
		logrus.Infof(errMessage)
		fmt.Println(errMessage)
		return
	}
	GMongoClient = c
	logrus.Infof("mongodb连接成功!")
	fmt.Println("mongodb连接成功!")
}
