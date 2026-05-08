package aliyunutils

import (
	"encoding/json"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/dysmsapi"
	"github.com/sirupsen/logrus"
)

type SmsParam struct {
	RegionId     string
	AccessId     string
	AccessKey    string
	SignName     string
	TemplateCode string
	Phone        string
	VerifyCode   string
}

type VerifyTemplateParam struct {
	Code string `json:"code"`
}

func SendVerifySms(smsParam SmsParam) error {
	param := VerifyTemplateParam{
		Code: smsParam.VerifyCode,
	}

	paramJson, _ := json.Marshal(param)
	client, err := dysmsapi.NewClientWithAccessKey(smsParam.RegionId, smsParam.AccessId, smsParam.AccessKey)
	request := dysmsapi.CreateSendSmsRequest()
	request.Scheme = "https"
	request.PhoneNumbers = smsParam.Phone
	request.SignName = smsParam.SignName
	request.TemplateCode = smsParam.TemplateCode
	request.TemplateParam = string(paramJson)
	response, err := client.SendSms(request)
	if err != nil || response.Code != "OK" {
		logrus.Errorf("SendSms错误:%+v,response is %#v", err, response)
	}

	return err
}
