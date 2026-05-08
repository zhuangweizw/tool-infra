package js

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/cache"
	"gitlab.richmall.com.cn/tool/infra/wechat/context"
	"gitlab.richmall.com.cn/tool/infra/wechat/util"
	"time"
)

const getTicketURL = "https://api.weixin.qq.com/cgi-bin/ticket/getticket?access_token=%s&type=jsapi"

// Js struct
type Js struct {
	*context.Context
}

// Config 返回给用户jssdk配置信息
type Config struct {
	AppID     string `json:"app_id"`
	Timestamp int64  `json:"timestamp"`
	NonceStr  string `json:"nonce_str"`
	Signature string `json:"signature"`
}

// resTicket 请求jsapi_tikcet返回结果
type resTicket struct {
	util.CommonError
	Ticket    string `json:"ticket"`
	ExpiresIn int64  `json:"expires_in"`
}

// NewJs init
func NewJs(context *context.Context) *Js {
	js := new(Js)
	js.Context = context
	return js
}

// GetConfig 获取jssdk需要的配置参数
// uri 为当前网页地址
func (js *Js) GetConfig(uri string) (config *Config, err error) {
	config = new(Config)
	var ticketStr string
	ticketStr, err = js.GetTicket()
	if err != nil {
		return
	}
	appID := js.AppID
	if js.AuthorizerAppId != "" {
		appID = js.AuthorizerAppId
	}
	nonceStr := util.RandomStr(16)
	timestamp := util.GetCurrTs()
	str := fmt.Sprintf("jsapi_ticket=%s&noncestr=%s&timestamp=%d&url=%s", ticketStr, nonceStr, timestamp, uri)
	sigStr := util.Signature(str)

	config.AppID = appID
	config.NonceStr = nonceStr
	config.Timestamp = timestamp
	config.Signature = sigStr
	return
}

// GetTicket 获取jsapi_ticket
func (js *Js) GetTicket() (ticketStr string, err error) {
	js.GetJsAPITicketLock().Lock()
	defer js.GetJsAPITicketLock().Unlock()
	appID := js.AppID
	if js.AuthorizerAppId != "" {
		appID = js.AuthorizerAppId
	}

	//先从cache中取
	jsAPITicketCacheKey := fmt.Sprintf("ticket_%s", appID)
	val := cache.Get(jsAPITicketCacheKey)
	if val == nil {
		return "", fmt.Errorf("cann't get jsapi ticket")
	}

	var ticket resTicket
	json.Unmarshal(val, &ticket)
	ticketStr = ticket.Ticket
	return
	//ticket, err = js.getTicketFromServer()
	//if err != nil {
	//	return
	//}
	//ticketStr = ticket.Ticket
	//return
}

// AuthorizerJsTicket 第三方公众号
type AuthorizerJsTicket struct {
	Ticket    string `json:"ticket"`
	ExpiresIn int64  `json:"expires"`
}

// getTicketFromServer 强制从服务器中获取ticket
// 更新ticket
func (js *Js) GetTicketFromServer(accessToken string) (*AuthorizerJsTicket, error) {
	var response []byte
	var err error
	at := AuthorizerJsTicket{}
	ticket := resTicket{}
	url := fmt.Sprintf(getTicketURL, accessToken)
	response, err = util.HTTPGet(url)
	err = json.Unmarshal(response, &ticket)
	if err != nil {
		return &at, err
	}

	if ticket.ErrCode != 0 {
		err = fmt.Errorf("getTicket Error : errcode=%d , errmsg=%s", ticket.ErrCode, ticket.ErrMsg)
		return &at, err
	}
	expires := ticket.ExpiresIn
	at.Ticket = ticket.Ticket
	at.ExpiresIn = time.Now().Unix() + expires - 900
	jsAPITicketCacheKey := fmt.Sprintf("ticket_%s", js.AppID)
	cache.Set(jsAPITicketCacheKey, at, expires)
	return &at, err
}
