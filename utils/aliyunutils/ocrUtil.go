package aliyunutils

import (
	"fmt"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapiutil "github.com/alibabacloud-go/openapi-util/service"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	stream  "github.com/alibabacloud-go/darabonba-stream/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/credentials-go/credentials"
)

func AliyunOcrRecognize(accesskeyId,accesskeySecret,recongnizeType,imageUrl,filePath string) (map[string]interface{},error) {
	// 创建阿里云凭证配置
	config := new(credentials.Config).
		SetType("access_key").
		SetAccessKeyId(accesskeyId).
		SetAccessKeySecret(accesskeySecret)

	// 根据配置创建凭证
	akCredential, err := credentials.NewCredential(config)

	// 获取凭证
	akCred, err := akCredential.GetCredential()
	if err != nil {
		return nil, fmt.Errorf("获取阿里云OCR配置失败: %v", err)
	}

	// 创建阿里云客户端
	client, err := openapi.NewClient(&openapi.Config{
		AccessKeyId:     akCred.AccessKeyId,
		AccessKeySecret: akCred.AccessKeySecret,
		Endpoint:        tea.String("ocr-api.cn-hangzhou.aliyuncs.com"),
	})

	if err != nil {
		return nil, fmt.Errorf("创建客户端失败: %v", err)
	}

	// 构建请求参数
	var request = &openapi.OpenApiRequest{}
	if imageUrl!= ""{
		request.Query = openapiutil.Query(map[string]*string{
			"Url": tea.String(imageUrl),
		})
	} else if filePath != ""{
		bodyStream := stream.ReadFromFilePath(tea.String(filePath))
		request.Body = bodyStream
	}


	// 构建API调用参数
	params := openapi.Params{
		Action:      tea.String(recongnizeType), // 识别营业执照
		Version:     tea.String("2021-07-07"),
		Protocol:    tea.String("HTTPS"),
		Method:      tea.String("POST"),
		AuthType:    tea.String("AK"),
		Style:       tea.String("V3"),
		Pathname:    tea.String("/"),
		ReqBodyType: tea.String("json"),
		BodyType:    tea.String("json"),
	}

	// 调用API
	response, err := client.CallApi(&params, request, &util.RuntimeOptions{})
	if err != nil {
		return nil, fmt.Errorf("API调用失败: %v", err)
	}
	return response,nil
}