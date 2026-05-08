package aliyunutils

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"strings"
	"time"
)

var expire_time int64 = 300

type Config struct {
	Host            string
	Endpoint        string
	BucketName      string
	AccessKeyId     string
	AccessKeySecret string
	UploadDir       string
}
type ConfigStruct struct {
	Expiration string     `json:"expiration"`
	Conditions [][]string `json:"conditions"`
}
type PolicyToken struct {
	AccessKeyId string `json:"accessid"`
	Host        string `json:"host"`
	Expire      int64  `json:"expire"`
	Signature   string `json:"signature"`
	Policy      string `json:"policy"`
	Directory   string `json:"dir"`
}

func get_gmt_iso8601(expire_end int64) string {
	var tokenExpire = time.Unix(expire_end, 0).Format("2006-01-02T15:04:05Z")
	return tokenExpire
}
func handle_host(con *Config) {
	endPoint := strings.Replace(con.Endpoint, "http://", "", -1)
	endPoint = strings.Replace(endPoint, "https://", "", -1)
	con.Host = fmt.Sprint("https://", con.BucketName, ".", endPoint, )
}
func GetPolicyToken(con *Config) *PolicyToken {
	now := time.Now().Unix()
	expire_end := now + expire_time
	var tokenExpire = get_gmt_iso8601(expire_end)
	handle_host(con)
	//create post policy json
	var config ConfigStruct
	config.Expiration = tokenExpire
	var condition []string
	condition = append(condition, "starts-with")
	condition = append(condition, "$key")
	condition = append(condition, con.UploadDir)
	config.Conditions = append(config.Conditions, condition)
	//calucate signature
	result, _ := json.Marshal(config)
	debyte := base64.StdEncoding.EncodeToString(result)
	h := hmac.New(func() hash.Hash { return sha1.New() }, []byte(con.AccessKeySecret))
	io.WriteString(h, debyte)
	signedStr := base64.StdEncoding.EncodeToString(h.Sum(nil))
	var policyToken PolicyToken
	policyToken.AccessKeyId = con.AccessKeyId
	policyToken.Host = con.Host
	policyToken.Expire = expire_end
	policyToken.Signature = string(signedStr)
	policyToken.Directory = con.UploadDir
	policyToken.Policy = string(debyte)
	return &policyToken
}

//生成缩略图
func GetThumbPicOssUrl(originalOssUrl string, width int, height int) string {
	thumbPicOssUrl := originalOssUrl
	if strings.Contains(thumbPicOssUrl, "?x-oss-process=image/resize,m_fill") {
		return thumbPicOssUrl
	}
	if width > 0 || height > 0 {
		thumbPicOssUrl = fmt.Sprint(thumbPicOssUrl, "?x-oss-process=image/resize,m_fill")
		if width > 0 {
			thumbPicOssUrl = fmt.Sprint(thumbPicOssUrl, ",w_", width)
		}
		if height > 0 {
			thumbPicOssUrl = fmt.Sprint(thumbPicOssUrl, ",h_", height)
		}
	}
	return thumbPicOssUrl
}
