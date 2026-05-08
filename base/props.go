package base

import (
	"fmt"
	log "github.com/sirupsen/logrus"
	"github.com/tietang/props/kvs"
	"gitlab.richmall.com.cn/tool/infra"
	"os"
	"strings"
	"sync"
)

var props kvs.ConfigSource

func Props() kvs.ConfigSource {
	Check(props)
	return props
}

type PropsStarter struct {
	infra.BaseStarter
}

func (p *PropsStarter) Init(ctx infra.StarterContext) {
	props = ctx.Props()
	log.Info("初始化配置.")
	GetAppSetting()
	GetJwtSetting()
	GetCacheSetting()
	GetPathSetting()
	GetPoolSetting()
	GetCmsCenterSetting()
	GetOpenIMSetting() // 初始化 OpenIM 配置
}

type AppSetting struct {
	Port         string
	Name         string
	Ip           string
	Tag          string //系统版本标签 release debug
	ImageTag     string //图片环境标签
	MasterUrl    string // 地址
	DomainId     string // 大商户id
	DomainKey    string //大商户key
	CenterDomain string //中心域名
	ProxyUrl     string //代理地址
	Erp3dDomain  string
	AiDomain     string
}
type PoolSetting struct {
	InstanceId string
	UnitId     string
	ProductId  string
	ProjectId  string
}

type JwtSetting struct {
	OpenJwt        bool
	JwtTimeout     int64
	RefreshTimeout int64
	Secret         string
	RefreshSecret  string
	IgnoreURLs     string
	IgnoreURL      []string
}
type MongodbSetting struct {
	Uri      string
	Database string
}
type CmsCenterSetting struct {
	Host string
}

// OpenIMSetting OpenIM 配置
type OpenIMSetting struct {
	BaseURL     string `kvs:"base_url"`
	Secret      string `kvs:"secret"`
	AdminUserID string `kvs:"admin_user_id"`
	WSPort      int    `kvs:"ws_port"`
}

var jwtSetting *JwtSetting
var jwtSettingOnce sync.Once

type PathSetting struct {
	Static  string //静态文件目录
	Upload  string
	Views   string //前端目录
	Exports string //导出的excel等
}

var appSetting *AppSetting
var appSettingOnce sync.Once
var poolSetting *PoolSetting
var poolSettingOnce sync.Once

var pathSetting *PathSetting
var pathSettingOnce sync.Once

var mongodbSetting *MongodbSetting
var mongodbSettingOnce sync.Once

var cmsCenterSetting *CmsCenterSetting
var cmsCenterSettingOnce sync.Once

var openIMSetting *OpenIMSetting
var openIMSettingOnce sync.Once

func GetAppSetting() *AppSetting {
	appSettingOnce.Do(func() {
		appSetting = new(AppSetting)
		appSetting.Port = props.GetDefault("app.server.port", "")
		appSetting.Name = props.GetDefault("app.name", "")
		appSetting.Ip = props.GetDefault("app.ip", "")
		appSetting.Tag = props.GetDefault("app.tag", "")
		appSetting.ImageTag = props.GetDefault("app.imageTag", "")
		appSetting.MasterUrl = props.GetDefault("app.masterUrl", "")
		appSetting.CenterDomain = props.GetDefault("app.centerDomain", "")
		appSetting.ProxyUrl = props.GetDefault("app.proxyUrl", "")
		appSetting.Erp3dDomain = props.GetDefault("app.erp3dDomain", "")
		appSetting.AiDomain = props.GetDefault("app.aiDomain", "")
	})
	return appSetting
}

func GetPoolSetting() *PoolSetting {
	poolSettingOnce.Do(func() {
		poolSetting = new(PoolSetting)
		poolSetting.InstanceId = props.GetDefault("pool.instanceId", "")
		poolSetting.UnitId = props.GetDefault("pool.unitId", "")
		poolSetting.ProductId = props.GetDefault("pool.productId", "")
		poolSetting.ProjectId = props.GetDefault("pool.projectId", "")
	})
	return poolSetting
}

func GetMongodbSetting() *MongodbSetting {
	mongodbSettingOnce.Do(func() {
		mongodbSetting = new(MongodbSetting)
		mongodbSetting.Uri = props.GetDefault("mongodb.uri", "")
		mongodbSetting.Database = props.GetDefault("mongodb.database", "log")
	})
	return mongodbSetting
}

func GetPathSetting() *PathSetting {
	pathSettingOnce.Do(func() {
		pathSetting = new(PathSetting)
		name := props.GetDefault("app.name", "")
		if name == "" {
			panic(fmt.Errorf("没有设定项目名称"))
		}
		localDir, _ := os.Getwd()
		dir := strings.Replace(localDir, "\\", "/", -1)
		dir = substr(dir, 0, strings.LastIndex(dir, name))
		if _, err := os.Stat(fmt.Sprint(dir, name, "/brun")); err == nil {
			pathSetting.Static = fmt.Sprint(dir, name, "/brun/static/")
			pathSetting.Upload = fmt.Sprint(dir, name, "/brun/upload/")
			pathSetting.Views = fmt.Sprint(dir, name, "/brun/views/")
			pathSetting.Exports = fmt.Sprint(dir, name, "/brun/upload/exports/")
		} else {
			pathSetting.Static = fmt.Sprint(localDir, "/static/")
			pathSetting.Upload = fmt.Sprint(localDir, "/upload/")
			pathSetting.Views = fmt.Sprint(localDir, "/views/")
			pathSetting.Exports = fmt.Sprint(localDir, "/upload/exports/")
		}
		if _, err := os.Stat(pathSetting.Upload); err != nil {
			if err := os.Mkdir(pathSetting.Upload, 0777); err != nil {
				panic(fmt.Errorf("创建upload错误"))
			}
		}
		log.Warnf("Static文件夹%v", pathSetting.Static)
		log.Warnf("Upload文件夹%v", pathSetting.Upload)
	})
	return pathSetting
}

func GetCmsCenterSetting() *CmsCenterSetting {
	cmsCenterSettingOnce.Do(func() {
		cmsCenterSetting = new(CmsCenterSetting)
		cmsCenterSetting.Host = props.GetDefault("cms-center.host", "https://tcenterapi.richmall.com.cn")
	})
	return cmsCenterSetting
}

func GetOpenIMSetting() *OpenIMSetting {
	openIMSettingOnce.Do(func() {
		openIMSetting = new(OpenIMSetting)
		err := kvs.Unmarshal(Props(), openIMSetting, "openim")
		if err != nil {
			log.Warn("OpenIM configuration not found or invalid")
		}
	})
	return openIMSetting
}

type CacheSetting struct {
	CacheType   string
	CacheTable  string
	CacheSynUrl string
}

var cacheSetting *CacheSetting
var cacheSettingOnce sync.Once

func GetJwtSetting() *JwtSetting {
	jwtSettingOnce.Do(func() {
		jwtSetting = new(JwtSetting)
		err := kvs.Unmarshal(Props(), jwtSetting, "jwt")
		if err != nil {
			panic(err)
		}
		jwtSetting.IgnoreURL = strings.Split(jwtSetting.IgnoreURLs, ",")
	})
	return jwtSetting
}

func GetCacheSetting() *CacheSetting {
	cacheSettingOnce.Do(func() {
		cacheSetting = new(CacheSetting)
		err := kvs.Unmarshal(Props(), cacheSetting, "cache")
		if err != nil {
			panic(err)
		}
	})
	return cacheSetting
}

func substr(s string, pos, length int) string {
	runes := []rune(s)
	l := pos + length
	if l > len(runes) {
		l = len(runes)
	}
	return string(runes[pos:l])
}
