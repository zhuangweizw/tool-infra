package subscribe

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/wechat/context"
	"gitlab.richmall.com.cn/tool/infra/wechat/util"
)

const (
	subscribeNoticeSend = "https://api.weixin.qq.com/cgi-bin/message/subscribe/bizsend"
)

// Subscribe 订阅通知
type Subscribe struct {
	*context.Context
}

// NewSubscribe实例化
func NewSubscribe(context *context.Context) *Subscribe {
	sub := new(Subscribe)
	sub.Context = context
	return sub
}

// 订阅通知
type SubscribeNoticeMessage struct {
	ToUser      string               `json:"touser"`                //接受者OpenID
	TemplateId  string               `json:"template_id"`           //所需下发的订阅模板id
	Page        string               `json:"page,omitempty"`        //可选,跳转网页时填写
	MiniProgram MiniprogramSource    `json:"miniprogram,omitempty"` //可选,跳转至小程序地址
	Data        map[string]*DataItem `json:"data"`                  //模板内容，格式形如 { "key1": { "value": any }, "key2": { "value": any } }
}

type MiniprogramSource struct {
	AppID    string `json:"appid"`    //所需跳转到的小程序appid（该小程序appid必须与发模板消息的公众号是绑定关联关系）
	PagePath string `json:"pagepath"` //所需跳转到小程序的具体页面路径，支持带参数,（示例index?foo=bar）
}

// DataItem 模版内某个 .DATA 的值
type DataItem struct {
	Value string `json:"value"`
}

// Send 发送客服消息
func (sub *Subscribe) Send(msg *SubscribeNoticeMessage) error {
	var accessToken string
	var err error
	if sub.Context.AuthorizerAppId != "" { //第三方授权
		accessToken, err = sub.Context.GetAuthrAccessToken(sub.Context.AuthorizerAppId)
	} else {
		accessToken, err = sub.Context.GetAuthrAccessToken(sub.Context.AppID)
	}
	if err != nil {
		return err
	}
	uri := fmt.Sprintf("%s?access_token=%s", subscribeNoticeSend, accessToken)
	response, err := util.PostJSON(uri, msg)
	var result util.CommonError
	err = json.Unmarshal(response, &result)
	if err != nil {
		return err
	}
	if result.ErrCode != 0 {
		err = fmt.Errorf("subscribe notice send error : errcode=%v , errmsg=%v", result.ErrCode, result.ErrMsg)
		return err
	}
	return nil
}
