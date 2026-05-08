package base

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"gitlab.richmall.com.cn/tool/infra"
	"github.com/gomodule/redigo/redis"
	"github.com/sirupsen/logrus"
	"github.com/tietang/props/kvs"
)

// heartbeatInfo 心跳信息结构（与 phish models.HeartbeatInfo JSON 兼容）
type heartbeatInfo struct {
	AppName          string  `json:"app_name"`
	Version          string  `json:"version"`
	Env              string  `json:"env"`
	HostServer       string  `json:"host_server"`
	LocalIP          string  `json:"local_ip"`
	PublicIP         string  `json:"public_ip"`
	AppPort          string  `json:"app_port"`
	ProcessID        int     `json:"process_id"`
	CPUUsage         float64 `json:"cpu_usage"`
	MemoryPercent    float64 `json:"memory_percent"`
	MemoryUsage      uint64  `json:"memory_usage"`
	TotalMemoryBytes uint64  `json:"total_memory_bytes"`
	StartTime        string  `json:"start_time"`
	RunningTimeValue string  `json:"running_time_value"`
	LastActiveTime   string  `json:"last_active_time"`
	ReleaseDesc      string  `json:"release_desc"`
	ProjectName      string  `json:"project_name"`
}

type memoryUsage struct {
	UsedPercent float64
	UsedBytes   uint64
	TotalBytes  uint64
}

var (
	opsRedisPool     *redis.Pool
	opsRedisPoolOnce sync.Once

	macCache     string
	macCacheTime time.Time
	macCacheLock sync.RWMutex

	localIPCache     string
	localIPCacheTime time.Time
	localIPCacheLock sync.RWMutex

	publicIPCache     string
	publicIPCacheTime time.Time
	publicIPCacheLock sync.RWMutex
)

func initOpsRedis(conf kvs.ConfigSource) error {
	var initErr error
	opsRedisPoolOnce.Do(func() {
		addr := conf.GetDefault("redis.addr", "127.0.0.1:6379")
		password := conf.GetDefault("redis.password", "")
		db := conf.GetIntDefault("redis.db", 1)
		maxIdle := conf.GetIntDefault("redis.maxIdle", 2)
		maxActive := conf.GetIntDefault("redis.maxActive", 5)
		timeoutStr := conf.GetDefault("redis.timeout", "20s")
		timeout, parseErr := time.ParseDuration(timeoutStr)
		if parseErr != nil {
			timeout = 20 * time.Second
		}
		opsRedisPool = &redis.Pool{
			MaxIdle:     maxIdle,
			MaxActive:   maxActive,
			IdleTimeout: timeout,
			Dial: func() (redis.Conn, error) {
				c, e := redis.Dial("tcp", addr)
				if e != nil {
					return nil, e
				}
				if password != "" {
					if _, e := c.Do("AUTH", password); e != nil {
						c.Close()
						return nil, e
					}
				}
				if db != 0 {
					if _, e := c.Do("SELECT", db); e != nil {
						c.Close()
						return nil, e
					}
				}
				return c, nil
			},
			TestOnBorrow: func(c redis.Conn, t time.Time) error {
				if time.Since(t) < time.Minute {
					return nil
				}
				_, e := c.Do("PING")
				return e
			},
		}
		conn := opsRedisPool.Get()
		_, pingErr := conn.Do("PING")
		conn.Close()
		if pingErr != nil {
			initErr = fmt.Errorf("Ops Redis连接失败: %w", pingErr)
			return
		}
		logrus.Infof("Ops Redis连接池初始化成功: addr=%s, db=%d", addr, db)
	})
	return initErr
}

func getOpsRedis(key string) (string, error) {
	if opsRedisPool == nil {
		return "", errors.New("Ops Redis连接池未初始化")
	}
	conn := opsRedisPool.Get()
	defer conn.Close()
	return redis.String(conn.Do("GET", key))
}

func setOpsRedis(key string, value interface{}) error {
	if opsRedisPool == nil {
		return errors.New("Ops Redis连接池未初始化")
	}
	conn := opsRedisPool.Get()
	defer conn.Close()
	reply, err := conn.Do("SET", key, value)
	if err != nil {
		return err
	}
	replyStr, ok := reply.(string)
	if !ok || replyStr != "OK" {
		return fmt.Errorf("Ops Redis SET返回异常: %v", reply)
	}
	return nil
}

func getProcessID() int {
	return os.Getpid()
}

func getMacAddress() (string, error) {
	macCacheLock.RLock()
	if macCache != "" && time.Since(macCacheTime) < 10*time.Minute {
		defer macCacheLock.RUnlock()
		return macCache, nil
	}
	macCacheLock.RUnlock()

	macCacheLock.Lock()
	defer macCacheLock.Unlock()
	if macCache != "" && time.Since(macCacheTime) < 10*time.Minute {
		return macCache, nil
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", fmt.Errorf("获取网络接口失败: %w", err)
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}
		mac := iface.HardwareAddr.String()
		if mac != "" {
			macCache = mac
			macCacheTime = time.Now()
			return mac, nil
		}
	}
	return "", errors.New("未找到有效的 MAC 地址")
}

func getLocalIP() (string, error) {
	localIPCacheLock.RLock()
	if localIPCache != "" && time.Since(localIPCacheTime) < 10*time.Minute {
		defer localIPCacheLock.RUnlock()
		return localIPCache, nil
	}
	localIPCacheLock.RUnlock()

	localIPCacheLock.Lock()
	defer localIPCacheLock.Unlock()
	if localIPCache != "" && time.Since(localIPCacheTime) < 10*time.Minute {
		return localIPCache, nil
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", fmt.Errorf("获取网络接口失败: %w", err)
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip != nil && ip.To4() != nil {
				ipStr := ip.String()
				localIPCache = ipStr
				localIPCacheTime = time.Now()
				return ipStr, nil
			}
		}
	}
	return "", errors.New("未找到有效的内网 IP 地址")
}

func getPublicIP() (string, error) {
	publicIPCacheLock.RLock()
	if publicIPCache != "" && time.Since(publicIPCacheTime) < 10*time.Minute {
		defer publicIPCacheLock.RUnlock()
		return publicIPCache, nil
	}
	publicIPCacheLock.RUnlock()

	publicIPCacheLock.Lock()
	defer publicIPCacheLock.Unlock()
	if publicIPCache != "" && time.Since(publicIPCacheTime) < 10*time.Minute {
		return publicIPCache, nil
	}
	services := []string{
		"https://api.ipify.org",
		"https://ifconfig.me/ip",
		"https://icanhazip.com",
		"https://ident.me",
	}
	client := &http.Client{Timeout: 5 * time.Second}
	var lastErr error
	for _, service := range services {
		resp, err := client.Get(service)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("HTTP 状态码: %d", resp.StatusCode)
			continue
		}
		ip := strings.TrimSpace(string(body))
		if ip != "" {
			publicIPCache = ip
			publicIPCacheTime = time.Now()
			return ip, nil
		}
	}
	if lastErr != nil {
		return "", fmt.Errorf("获取公网 IP 失败: %w", lastErr)
	}
	return "", errors.New("所有服务均未返回有效的公网 IP")
}

func getCPUUsage() (float64, error) {
	interval := 100 * time.Millisecond
	var m1 runtime.MemStats
	runtime.ReadMemStats(&m1)
	startTime := time.Now()
	_ = runtime.NumGoroutine()
	_ = runtime.NumCPU()
	time.Sleep(interval)
	var m2 runtime.MemStats
	runtime.ReadMemStats(&m2)
	endTime := time.Now()
	elapsedNs := endTime.Sub(startTime).Nanoseconds()
	gcTime := int64(m2.PauseTotalNs - m1.PauseTotalNs)
	if gcTime < 0 {
		gcTime = 0
	}
	cpuTime := elapsedNs - gcTime
	if cpuTime < 0 {
		cpuTime = 0
	}
	cpuUsage := float64(cpuTime) / float64(elapsedNs) * 100
	numGoroutine := runtime.NumGoroutine()
	numCPU := runtime.NumCPU()
	if cpuUsage < 1 && numGoroutine > 0 {
		cpuUsage = float64(numGoroutine) / float64(numCPU*2) * 100
	}
	if cpuUsage > 100 {
		cpuUsage = 100
	}
	if cpuUsage < 0 {
		cpuUsage = 0
	}
	return cpuUsage, nil
}

func getMemoryUsage() (memoryUsage, error) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	totalBytes := m.Sys
	if totalBytes == 0 {
		totalBytes = uint64(8 * 1024 * 1024 * 1024)
	}
	usedBytes := m.Alloc
	var usedPercent float64
	if totalBytes > 0 {
		usedPercent = float64(usedBytes) / float64(totalBytes) * 100
	}
	if usedPercent > 100 {
		usedPercent = 100
	}
	return memoryUsage{
		UsedPercent: usedPercent,
		UsedBytes:   usedBytes,
		TotalBytes:  totalBytes,
	}, nil
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return "小于1分钟"
	}
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60
	var parts []string
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%d天", days))
	}
	if hours > 0 {
		parts = append(parts, fmt.Sprintf("%d小时", hours))
	}
	if minutes > 0 {
		parts = append(parts, fmt.Sprintf("%d分", minutes))
	}
	if len(parts) == 0 && seconds > 0 {
		parts = append(parts, fmt.Sprintf("%d秒", seconds))
	}
	if len(parts) == 0 {
		return "小于1分钟"
	}
	return strings.Join(parts, "")
}

// isHeartbeatEnabled 判断是否开启心跳注册（未配置或未开启均视为不注册）
// 支持 [app] 段下的 app.heartbeat.enabled 与 [heartbeat] 段下的 heartbeat.enabled；value 支持行内注释
func isHeartbeatEnabled(props kvs.ConfigSource) bool {
	enabled := props.GetDefault("app.heartbeat.enabled", props.GetDefault("heartbeat.enabled", "false"))
	enabled = strings.TrimSpace(enabled)
	if i := strings.Index(enabled, ";"); i >= 0 {
		enabled = strings.TrimSpace(enabled[:i])
	}
	v := strings.ToLower(enabled)
	return v == "true" || v == "1" || v == "on" || v == "yes"
}

// RegisterHeartbeat 注册心跳信息到 Redis（完整实现在 infra 内，供启动器及 phish 兼容调用）
// updateCreateTime: true 表示更新启动时间为当前时间，false 表示保持原有启动时间
// conf: 配置源，若为 nil 则从 base.Props() 获取
// 未开启心跳开关或必填配置缺失时不注册，直接返回 nil
func RegisterHeartbeat(updateCreateTime bool, conf kvs.ConfigSource) error {
	var props kvs.ConfigSource
	if conf != nil {
		props = conf
	} else {
		props = Props()
		if props == nil {
			return errors.New("无法获取配置信息")
		}
	}
	if !isHeartbeatEnabled(props) {
		return nil
	}

	redisAddr := props.GetDefault("redis.addr", "")
	redisPassword := props.GetDefault("redis.password", "")
	if redisAddr == "" || redisPassword == "" {
		fmt.Printf("心跳未注册：以下 Redis 配置未在 config.ini 的 [redis] 段中设置，请补充后重启：\n")
		if redisAddr == "" {
			fmt.Printf("  addr = ; Redis 地址 (redis.addr)\n")
		}
		if redisPassword == "" {
			fmt.Printf("  password = ; Redis 密码 (redis.password)\n")
		}
		return nil
	}

	if err := initOpsRedis(props); err != nil {
		return err
	}

	appName := props.GetDefault("app.name", "")
	version := props.GetDefault("app.version", "")
	env := props.GetDefault("app.env", "")
	hostServer := props.GetDefault("app.host-ser", "")
	appPort := props.GetDefault("app.server.port", "")
	releaseDesc := props.GetDefault("app.release.desc", "")
	projectName := props.GetDefault("app.project.name", "")

	if appName == "" || version == "" || env == "" || hostServer == "" || appPort == "" || releaseDesc == "" || projectName == "" {
		fmt.Printf("心跳未注册：以下必填配置未在 config.ini 的 [app] 段中设置，请补充后重启：\n")
		if appName == "" {
			fmt.Printf("  name = ; 应用名称 (app.name)\n")
		}
		if version == "" {
			fmt.Printf("  version = ; 版本 (app.version)\n")
		}
		if env == "" {
			fmt.Printf("  env = ; 环境 (app.env)\n")
		}
		if hostServer == "" {
			fmt.Printf("  host-ser = ; 所属服务器 (app.host-ser)\n")
		}
		if appPort == "" {
			fmt.Printf("  server.port = ; 应用端口 (app.server.port)\n")
		}
		if releaseDesc == "" {
			fmt.Printf("  release.desc = ; 发版描述 (app.release.desc)\n")
		}
		if projectName == "" {
			fmt.Printf("  project.name = ; 所属项目 (app.project.name)\n")
		}
		return nil
	}

	processID := getProcessID()
	localIP, err := getLocalIP()
	if err != nil {
		return fmt.Errorf("获取本机内网IP失败: %w", err)
	}
	publicIP, err := getPublicIP()
	if err != nil {
		publicIP = localIP
	}
	cpuUsage, err := getCPUUsage()
	if err != nil {
		cpuUsage = 0
	}
	memUsage, err := getMemoryUsage()
	if err != nil {
		memUsage = memoryUsage{UsedPercent: 0, UsedBytes: 0, TotalBytes: 0}
	}
	mac, err := getMacAddress()
	if err != nil {
		return fmt.Errorf("获取MAC地址失败: %w", err)
	}

	redisKey := fmt.Sprintf("hb:phish:%s", mac)
	var startTime string
	if updateCreateTime {
		startTime = time.Now().Format("2006-01-02 15:04:05")
	} else {
		existingValue, err := getOpsRedis(redisKey)
		if err == nil && existingValue != "" {
			var existingInfo heartbeatInfo
			if json.Unmarshal([]byte(existingValue), &existingInfo) == nil && existingInfo.StartTime != "" {
				startTime = existingInfo.StartTime
			} else {
				startTime = time.Now().Format("2006-01-02 15:04:05")
			}
		} else {
			startTime = time.Now().Format("2006-01-02 15:04:05")
		}
	}

	startTimeObj, err := time.Parse("2006-01-02 15:04:05", startTime)
	if err != nil {
		startTimeObj = time.Now()
	}
	runningTime := formatDuration(time.Since(startTimeObj))
	lastActiveTime := time.Now().Format("2006-01-02 15:04:05")

	info := heartbeatInfo{
		AppName:          appName,
		Version:          version,
		Env:              env,
		HostServer:       hostServer,
		LocalIP:          localIP,
		PublicIP:         publicIP,
		AppPort:          appPort,
		ProcessID:        processID,
		CPUUsage:         cpuUsage,
		MemoryPercent:    memUsage.UsedPercent,
		MemoryUsage:      memUsage.UsedBytes,
		TotalMemoryBytes: memUsage.TotalBytes,
		StartTime:        startTime,
		RunningTimeValue: runningTime,
		LastActiveTime:   lastActiveTime,
		ReleaseDesc:      releaseDesc,
		ProjectName:      projectName,
	}
	jsonData, err := json.Marshal(info)
	if err != nil {
		return fmt.Errorf("序列化心跳信息失败: %w", err)
	}
	if err = setOpsRedis(redisKey, string(jsonData)); err != nil {
		return fmt.Errorf("保存心跳信息到Redis失败: %w", err)
	}
	fmt.Printf("心跳注册成功: %s\n", redisKey)
	return nil
}

// HeartbeatStarter 应用启动时注册心跳到 Redis，并每 2 分钟常驻刷新
type HeartbeatStarter struct {
	infra.BaseStarter
	stopCh chan struct{}
}

func (s *HeartbeatStarter) Setup(ctx infra.StarterContext) {
	props := ctx.Props()
	if !isHeartbeatEnabled(props) {
		return
	}
	if err := initOpsRedis(props); err != nil {
		panic(err)
	}
}

func (s *HeartbeatStarter) Start(ctx infra.StarterContext) {
	props := ctx.Props()
	if !isHeartbeatEnabled(props) {
		fmt.Printf("注意：心跳未开启，请在config.ini中配置 heartbeat.enabled=true 开启心跳\n")
		return
	}
	if err := RegisterHeartbeat(true, props); err != nil {
		panic(err)
	}
	s.stopCh = make(chan struct{})
	go func() {
		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-s.stopCh:
				return
			case <-ticker.C:
				if err := RegisterHeartbeat(false, props); err != nil {
					fmt.Printf("心跳刷新失败: %v\n", err)
				} else {
					fmt.Printf("心跳刷新执行完成: %s\n", time.Now().Format("2006-01-02 15:04:05"))
				}
			}
		}
	}()
}

func (s *HeartbeatStarter) Stop(ctx infra.StarterContext) {
	if s.stopCh != nil {
		close(s.stopCh)
		s.stopCh = nil
	}
}
