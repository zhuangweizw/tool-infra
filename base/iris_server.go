package base

import (
	"fmt"
	"github.com/kataras/iris/v12"
	"github.com/kataras/iris/v12/middleware/logger"
	"github.com/kataras/iris/v12/middleware/recover"
	log "github.com/sirupsen/logrus"
	"gitlab.richmall.com.cn/tool/infra"
	"net"
	"time"
)

var irisApplication *iris.Application

func Iris() *iris.Application {
	Check(irisApplication)
	return irisApplication
}

type IrisServerStarter struct {
	infra.BaseStarter
}

func (i *IrisServerStarter) Init(ctx infra.StarterContext) {
	//创建iris application实例
	irisApplication = initIris()
	//日志组件配置和扩展
	logger := irisApplication.Logger()
	logger.Install(log.StandardLogger())

}

// 自定义全局中间件函数
func trafficMiddleware() iris.Handler {
	return func(ctx iris.Context) {
		startTime := time.Now()
		// 调用下一个处理函数
		ctx.Next()
		// 获取客户端IP（优先从X-Forwarded-For头部获取，适用于代理环境）
		clientIP := ctx.GetHeader("X-Forwarded-For")
		if clientIP == "" {
			// 如果头部不存在，直接获取远程地址（需处理端口部分）
			ipPort := ctx.RemoteAddr()
			if ipPort != "" {
				ip, _, err := net.SplitHostPort(ipPort)
				if err == nil {
					clientIP = ip
				}
			}
		}
		// 记录请求信息
		duration := time.Since(startTime)
		currentTime := time.Now().Format("2006-01-02.15:04:05.000000")
		fmt.Printf(
			"[%s] Traffic Log-IP: %s | Method: %s | Path: %s | Status: %d | Duration: %v\n",
			currentTime,
			clientIP, // 新增的IP记录
			ctx.Method(),
			ctx.Path(),
			ctx.GetStatusCode(),
			duration,
		)
	}
}

func (i *IrisServerStarter) Setup(ctx infra.StarterContext) {

}
func (i *IrisServerStarter) Start(ctx infra.StarterContext) {
	//和logrus日志级别保持一致
	Iris().Logger().SetLevel(ctx.Props().GetDefault("log.level", "info"))
	// 添加全局中间件
	if ctx.Props().GetDefault("log.traffic.middleware", "false") == "true" {
		Iris().UseGlobal(trafficMiddleware())
	}
	//把路由信息打印到控制台
	routes := Iris().GetRoutes()
	for _, r := range routes {
		log.Infof("Route: %s %s", r.Method, r.Path)
	}
	//启动iris
	port := ctx.Props().GetDefault("app.server.port", "18080")
	Iris().Run(iris.Addr(":" + port))
}
func (i *IrisServerStarter) StartBlocking() bool {
	return true
}

func initIris() *iris.Application {
	app := iris.New()
	app.Use(recover.New())
	// 主要中间件的配置:recover,日志输出中间件的自定义
	cfg := logger.Config{
		Status:             true,
		IP:                 true,
		Method:             true,
		Path:               true,
		Query:              true,
		MessageContextKeys: []string{"logger_message"},
		MessageHeaderKeys:  []string{"User-Agent"},
		LogFunc: func(endTime time.Time, latency time.Duration,
			status, ip, method, path string,
			message interface{},
			headerMessage interface{}) {
			app.Logger().Infof("| %s | %s | %s | %s | %s | %s | %+v | %+v",
				endTime.Format("2006-01-02.15:04:05.000000"),
				latency.String(), status, ip, method, path, headerMessage, message,
			)
		},
	}
	app.Use(logger.New(cfg))
	return app
}
