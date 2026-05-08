package lianlianutils

import (
	"bytes"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"io"
	"net/http"
	"strings"
	"time"
)

func GetHeaders(env string, data []byte) map[string]string {
	signature, _ := Sign(env, string(data))
	// 设置请求头
	headers := map[string]string{
		"Content-Type":   "application/json;charset=utf-8",
		"Signature-Type": "RSA",
		"Signature-Data": signature,
	}
	return headers
}

// GetOpenApiHeaders 获取OpenApi请求头
func GetOpenApiHeaders(env, platformId, mchId, spNo string, data []byte) map[string]string {
	signature, _ := Sign(env, string(data))
	// 设置请求头
	headers := map[string]string{
		"Content-Type":   "application/json;charset=utf-8",
		"Signature-Type": "RSA",
		"Signature-Data": signature,
		"timestamp":      utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS), //时间戳
		//"platform_id":    platformId,                                         //平台商户号
		//"mch_id":         mchId,                                              //商户在连连系统中的唯一标识，mch_id和sp_no需传其一即可
		//"sp_no":          spNo,                                               //服务商编号，mch_id和sp_no需传其一即可
	}
	if mchId != "" && spNo == "" {
		headers["mch_id"] = mchId
	} else if spNo != "" && mchId == "" {
		headers["sp_no"] = spNo
	}
	if platformId != "" {
		headers["platform_id"] = platformId
	}
	return headers
}

// 发送POST请求，返回响应体内容和错误信息
func SendPOSTRequest(url string, headers map[string]string, data []byte) ([]byte, error) {
	client := &http.Client{}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return nil, fmt.Errorf("创建POST请求出错: %v", err)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("发送POST请求出错: %v", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体内容出错: %v", err)
	}
	return respBody, nil
}

func GetEncrypt(flagChnl string) string {
	if flagChnl == FlagChnlPCH5 {
		return EncryptSM2
	}
	return EncryptRsa
}

// GetApiUrl 根据指定的环境和路径返回完整的API URL
//
// 参数：
//
//	path: API的路径，可以是相对路径，如果路径不以斜杠("/")开头，则会自动添加。
//	env: 环境标识，用于从LianDomains映射中获取对应的域名。如果指定的环境不存在，则默认使用生产环境的域名。
//
// 返回值：
//
//	返回拼接后的完整API URL字符串。
func GetApiUrl(env, path string) string {
	// 获取对应环境的域名，如果环境不存在，默认使用生产环境
	domain, ok := LianDomains[env]
	if !ok {
		domain = LianDomains["production"] // 默认使用生产环境
	}

	// 确保路径以斜杠开头
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	// 拼接域名和路径
	return fmt.Sprintf("%s%s", domain, path)
}

// GetFileUrl 根据给定的环境和路径返回文件的 URL。
//
// 参数：
//
//	env: 环境名称，例如 "development"、"testing"、"production" 等。
//	path: 文件的路径，不包含域名部分。
//
// 返回值：
//
//	返回拼接后的文件 URL。
func GetFileUrl(env, path string) string {
	// 获取对应环境的域名，如果环境不存在，默认使用生产环境
	domain, ok := LianFileDomains[env]
	if !ok {
		domain = LianFileDomains["production"] // 默认使用生产环境
	}

	// 确保路径以斜杠开头
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	// 拼接域名和路径
	return fmt.Sprintf("%s%s", domain, path)
}

func GetGwUrl(env, path string) string {
	// 获取对应环境的域名，如果环境不存在，默认使用生产环境
	domain, ok := LianGwDomains[env]
	if !ok {
		domain = LianGwDomains["production"] // 默认使用生产环境
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return fmt.Sprintf("%s%s", domain, path)
}
