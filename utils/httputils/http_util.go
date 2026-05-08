package httputils

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
)

func PostJson(urlStr string, dataStr string) (body []byte, err error) {
	req, err := http.NewRequest("POST", urlStr, bytes.NewBuffer([]byte(dataStr)))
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
		err = fmt.Errorf("远程调用失败:" + urlStr)
		return
	}
	return
}

func PostProxyJson(urlStr, proxyUrlStr string, dataStr string) (body []byte, err error) {
	if proxyUrlStr == "" {
		body, err = PostJson(urlStr, dataStr)
		return
	}
	proxyURL, err := url.Parse(proxyUrlStr)
	if err != nil {
		return
	}
	// 设置http.Transport的Proxy属性
	transport := &http.Transport{
		Proxy: http.ProxyURL(proxyURL),
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // 忽略TLS证书验证
		},
	}
	req, err := http.NewRequest("POST", urlStr, bytes.NewBuffer([]byte(dataStr)))
	req.Header.Set("Content-Type", "application/json")
	// 创建http.Client并设置Transport
	client := &http.Client{
		Transport: transport,
	}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	body, _ = ioutil.ReadAll(resp.Body)

	if resp.Status != "200 " && resp.Status != "200 OK" {
		//fmt.Println("接口调用失败")
		err = fmt.Errorf("远程调用失败:" + urlStr)
		return
	}
	return
}

// http get 返回header
func GetH(urlStr string) (body []byte, header map[string][]string, err error) {
	req, err := http.NewRequest("GET", urlStr, nil)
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
		err = fmt.Errorf("远程调用失败:" + urlStr)
		return
	}
	return
}

func GetProxyH(urlStr, proxyUrlStr string) (body []byte, header map[string][]string, err error) {
	if proxyUrlStr == "" {
		body, header, err = GetH(urlStr)
		return
	}
	proxyURL, err := url.Parse(proxyUrlStr)
	if err != nil {
		return
	}
	// 设置http.Transport的Proxy属性
	transport := &http.Transport{
		Proxy: http.ProxyURL(proxyURL),
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // 忽略TLS证书验证
		},
	}
	req, err := http.NewRequest("GET", urlStr, nil)
	// 创建http.Client并设置Transport
	client := &http.Client{
		Transport: transport,
	}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	header = resp.Header
	body, _ = ioutil.ReadAll(resp.Body)
	if resp.Status != "200 OK" {
		err = fmt.Errorf("远程调用失败:" + urlStr)
		return
	}
	return
}
