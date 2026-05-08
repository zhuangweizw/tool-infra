package utils

import (
	"bytes"
	"crypto/tls"
	"errors"
	"github.com/kataras/iris/v12"
	"io/ioutil"
	"net/http"
	"net/url"
	"reflect"
	"strings"
)

func ReadRequest(ctx iris.Context, jsonObjectPtr interface{}) error {
	err := ctx.ReadJSON(&jsonObjectPtr)
	if err != nil {
		return err
	}
	userId := ctx.Values().Get("user_id")
	unitId := ctx.GetHeader("unit_id")
	employee := ctx.GetHeader("employee_id")
	t := reflect.ValueOf(jsonObjectPtr)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if userId != nil {
		t.FieldByName("UserId").Set(reflect.ValueOf(userId))
	}
	if unitId != "" {
		t.FieldByName("UnitId").Set(reflect.ValueOf(unitId))
	}
	if employee != "" {
		t.FieldByName("EmployeeId").Set(reflect.ValueOf(employee))
	}

	return nil
}

func PostJson(url string, dataStr string) (body []byte, err error) {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer([]byte(dataStr)))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, _ = ioutil.ReadAll(resp.Body)

	if resp.Status != "200 " && resp.Status != "200 OK" {
		//fmt.Println("接口调用失败")
		err = errors.New("远程调用失败:" + url)
		return
	}
	return
}

func Post(url string, dataStr string) (body []byte, err error) {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer([]byte(dataStr)))
	req.Header.Set("Content-Type", "application/form-data")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, _ = ioutil.ReadAll(resp.Body)

	if resp.Status != "200 OK" {
		//fmt.Println("接口调用失败")
		err = errors.New("远程调用失败:" + url)
		return
	}
	return
}

func PostFile(url string, dataStr string) (body []byte, err error) {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer([]byte(dataStr)))
	req.Header.Set("Content-Type", "multipart/form-data")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, _ = ioutil.ReadAll(resp.Body)

	if resp.Status != "200 OK" {
		//fmt.Println("接口调用失败")
		err = errors.New("远程调用失败:" + url)
		return
	}
	return
}

func PostForm(url string, dataStr string) (body []byte, err error) {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer([]byte(dataStr)))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, _ = ioutil.ReadAll(resp.Body)

	if resp.Status != "200 OK" {
		//fmt.Println("接口调用失败")
		err = errors.New("远程调用失败:" + url)
		return
	}
	return
}

func Get(url string) (body []byte, err error) {
	req, err := http.NewRequest("GET", url, nil)
	// req.Header.Set("Content-Type", "application/form-data")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, _ = ioutil.ReadAll(resp.Body)
	if resp.Status != "200 " && resp.Status != "200 OK" {
		//fmt.Println("接口调用失败")
		err = errors.New("远程调用失败:" + url)
		return
	}
	return
}

// http get 返回header
func GetH(url string) (body []byte, header map[string][]string, err error) {
	req, err := http.NewRequest("GET", url, nil)
	// req.Header.Set("Content-Type", "application/form-data")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	header = resp.Header
	body, _ = ioutil.ReadAll(resp.Body)
	if resp.Status != "200 OK" {
		//fmt.Println("接口调用失败")
		err = errors.New("远程调用失败:" + url)
		return
	}
	return
}

func PostJsonHeader(url, dataStr string, header map[string]string) (body []byte, err error) {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer([]byte(dataStr)))
	req.Header.Set("Content-Type", "application/json")
	for key, value := range header {
		req.Header[key] = []string{value}
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, _ = ioutil.ReadAll(resp.Body)

	if resp.Status != "200 OK" {
		//fmt.Println("接口调用失败")
		err = errors.New("远程调用失败:" + url)
		return
	}
	return
}

func GetHeader(url string, header map[string]string) (body []byte, err error) {
	req, err := http.NewRequest("GET", url, nil)
	for key, value := range header {
		req.Header.Set(key, value)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body, _ = ioutil.ReadAll(resp.Body)

	if resp.Status != "200 OK" {
		//fmt.Println("接口调用失败")
		err = errors.New("远程调用失败:" + url)
		return
	}
	return
}

//ca证书的位置，需要绝对路径
//var (
//	WechatCertPath = `/home/wwwroot/oms-go/upload/cert/1493174032/apiclient_cert.pem`
//	WechatKeyPath  = `/home/wwwroot/oms-go/upload/cert/1493174032/apiclient_key.pem`
//)

// 采用单例模式初始化ca
func getTLSConfig(certPath string, keyPath string) (*tls.Config, error) {
	// load cert
	var _tlsConfig *tls.Config
	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return nil, err
	}
	_tlsConfig = &tls.Config{
		Certificates: []tls.Certificate{cert},
	}
	return _tlsConfig, nil
}

// 携带ca证书的安全请求
func SecurePost(url string, xmlContent []byte, certPath string, keyPath string) (*http.Response, error) {
	tlsConfig, err := getTLSConfig(certPath, keyPath)
	if err != nil {
		return nil, err
	}
	tr := &http.Transport{TLSClientConfig: tlsConfig}
	client := &http.Client{Transport: tr}
	return client.Post(
		url,
		"application/xml",
		bytes.NewBuffer(xmlContent))
}

func getTLSConfigV2(certContent, keyContent []byte) (*tls.Config, error) {
	// load cert
	var _tlsConfig *tls.Config
	cert, err := tls.X509KeyPair(certContent, keyContent)
	if err != nil {
		return nil, err
	}
	_tlsConfig = &tls.Config{
		Certificates: []tls.Certificate{cert},
	}
	return _tlsConfig, nil
}

func SecurePostV2(url string, xmlContent, certContent, keyContent []byte) (*http.Response, error) {
	tlsConfig, err := getTLSConfigV2(certContent, keyContent)
	if err != nil {
		return nil, err
	}
	tr := &http.Transport{TLSClientConfig: tlsConfig}
	client := &http.Client{Transport: tr}
	return client.Post(
		url,
		"application/xml",
		bytes.NewBuffer(xmlContent))
}

func ReadRemoteImgData(url string) []byte {
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	pix, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	return pix
}

func GetRealIp(ctx iris.Context) string {
	// 尝试从 X-Forwarded-For 头获取客户端IP
	clientIP := ctx.GetHeader("X-Forwarded-For")
	if clientIP == "" {
		// 若 X-Forwarded-For 头不存在，尝试从 X-Real-IP 头获取
		clientIP = ctx.GetHeader("X-Real-IP")
	}
	if clientIP == "" {
		// 若上述头都不存在，从 RemoteAddr 获取
		clientIP = ctx.RemoteAddr()
	}
	//判断有没有冒号
	if strings.Contains(clientIP, ":") {
		parts := strings.Split(clientIP, ":")
		clientIP = parts[0]
	}
	return clientIP
}

func GetJsonHeader(urlStr string, params map[string]string, headers map[string]string) (body []byte, err error) {
	// 解析 URL
	u, err := url.Parse(urlStr)
	if err != nil {
		return nil, err
	}

	// 设置查询参数
	query := u.Query()
	for key, value := range params {
		query.Set(key, value)
	}
	u.RawQuery = query.Encode()

	// 创建 GET 请求
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return nil, err
	}

	// 设置自定义 Header
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// 创建 HTTP 客户端并发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 检查响应状态码
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("http请求失败")
	}

	return body, nil
}
