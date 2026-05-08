package base

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"github.com/tietang/props/kvs"
	"gitlab.richmall.com.cn/tool/infra"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"os"
	"path"
	"time"
)

var DB *gorm.DB
var ERR error

type GormStarter struct {
	infra.BaseStarter
}
type dBConfig struct {
	Dialect         string
	Database        string
	User            string
	Password        string
	Host            string
	Port            int
	Charset         string
	URL             string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime int64
	Sslmode         string
	LogMode         string
	LogSave         bool
}

func (s *GormStarter) Setup(ctx infra.StarterContext) {

	conf := ctx.Props()
	//数据库配置
	var DBConfig dBConfig
	err := kvs.Unmarshal(conf, &DBConfig, "gmysql")
	if err != nil {
		panic(err)
	}
	url := fmt.Sprintf("%s:%s@(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		DBConfig.User,
		DBConfig.Password,
		DBConfig.Host,
		DBConfig.Port,
		DBConfig.Database,
		DBConfig.Charset)
	DBConfig.URL = url

	// 配置 gorm v2
	config := &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	}

	// 配置日志
	if DBConfig.LogMode == "true" || DBConfig.LogMode == "default" {
		if DBConfig.LogSave {
			now := time.Now()
			logFilePath := ""
			if dir, err := os.Getwd(); err == nil {
				logFilePath = dir + "/logs/"
			}
			if err := os.MkdirAll(logFilePath, 0777); err != nil {
				fmt.Println(err.Error())
			}
			logFileName := "sql-" + now.Format("2006-01-02") + ".log"
			//日志文件
			fileName := path.Join(logFilePath, logFileName)
			if _, err := os.Stat(fileName); err != nil {
				if _, err := os.Create(fileName); err != nil {
					fmt.Println(err.Error())
				}
			}
			//写入文件
			src, err := os.OpenFile(fileName, os.O_APPEND|os.O_WRONLY, os.ModeAppend)
			if err != nil {
				fmt.Println("err", err)
			}

			//实例化
			logrusLogger := logrus.New()

			//设置输出
			logrusLogger.Out = src

			//设置日志级别
			logrusLogger.SetLevel(logrus.DebugLevel)

			//设置日志格式
			logrusLogger.SetFormatter(&logrus.TextFormatter{
				TimestampFormat: "2006-01-02 15:04:05",
			})

			// 创建 gorm logger 适配器
			if DBConfig.LogMode == "true" {
				config.Logger = logger.New(
					logrusLogger,
					logger.Config{
						SlowThreshold:             time.Second,
						LogLevel:                  logger.Info,
						IgnoreRecordNotFoundError: true,
						Colorful:                  false,
					},
				)
			} else {
				config.Logger = logger.Default.LogMode(logger.Silent)
			}
		} else {
			if DBConfig.LogMode == "true" {
				config.Logger = logger.Default.LogMode(logger.Info)
			} else {
				config.Logger = logger.Default.LogMode(logger.Silent)
			}
		}
	} else {
		config.Logger = logger.Default.LogMode(logger.Silent)
	}

	// 打开数据库连接
	DB, ERR = gorm.Open(mysql.Open(DBConfig.URL), config)
	if ERR != nil {
		fmt.Println(ERR.Error())
		os.Exit(-1)
	}

	// 获取底层 sql.DB 设置连接池
	sqlDB, err := DB.DB()
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(-1)
	}
	sqlDB.SetMaxIdleConns(DBConfig.MaxIdleConns)
	sqlDB.SetMaxOpenConns(DBConfig.MaxOpenConns)
	if DBConfig.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(time.Duration(DBConfig.ConnMaxLifetime) * time.Second)
	}
}
