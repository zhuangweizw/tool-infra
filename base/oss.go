package base

import (
	"fmt"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"os"
)

type ossConf struct {
	Endpoint             string `json:"endpoint"`
	AccessKeyId          string `json:"accessKeyId"`
	AccessKeySecret      string `json:"accessKeySecret"`
	BucketName           string `json:"bucketName"`
}

func handleError(err error) {
	fmt.Println("Error:", err)
	os.Exit(-1)
}
func UploadToOss(localFileName string) (ossUrl string,err error){
	// Endpoint以杭州为例，其它Region请按实际情况填写。
	//endpoint := "http://oss-cn-hangzhou.aliyuncs.com"
	// 阿里云主账号AccessKey拥有所有API的访问权限，风险很高。强烈建议您创建并使用RAM账号进行API访问或日常运维，请登录 https://ram.console.aliyun.com 创建RAM账号。
	//accessKeyId := "<yourAccessKeyId>"
	//accessKeySecret := "<yourAccessKeySecret>"
	//bucketName := "<yourBucketName>"
	// <yourObjectName>上传文件到OSS时需要指定包含文件后缀在内的完整路径，例如abc/efg/123.jpg。
	//objectName := "<yourObjectName>"
	// <yourLocalFileName>由本地文件路径加文件名包括后缀组成，例如/users/local/myfile.txt。
	//localFileName := "<yourLocalFileName>"
	// 创建OSSClient实例。
	//client, err := oss.New(endpoint, accessKeyId, accessKeySecret)
	ossConf := ossConf{}
	client, err := oss.New(ossConf.Endpoint, ossConf.AccessKeyId, ossConf.AccessKeySecret)
	if err != nil {
		handleError(err)
	}
	// 获取存储空间。
	bucket, err := client.Bucket(ossConf.BucketName)
	if err != nil {
		//handleError(err)
		return
	}
	objectName := localFileName
	// 上传文件。
	err = bucket.PutObjectFromFile(objectName, localFileName)
	if err != nil {
		//handleError(err)
		return
	}
	//完整的oss路径
	ossUrl = ossConf.Endpoint + objectName
	return
}