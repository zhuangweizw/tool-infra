package wechat

import (
	"gitlab.richmall.com.cn/tool/infra/wechat/message"
	"gitlab.richmall.com.cn/tool/infra/wechat/open/mprogram"
	"gitlab.richmall.com.cn/tool/infra/wechat/open/mptype"
	"gitlab.richmall.com.cn/tool/infra/wechat/open/thirdplatform"
	"net/http"
	"sync"

	"gitlab.richmall.com.cn/tool/infra/wechat/cache"
	"gitlab.richmall.com.cn/tool/infra/wechat/context"
	"gitlab.richmall.com.cn/tool/infra/wechat/js"
	"gitlab.richmall.com.cn/tool/infra/wechat/material"
	"gitlab.richmall.com.cn/tool/infra/wechat/menu"
	"gitlab.richmall.com.cn/tool/infra/wechat/oauth"
	"gitlab.richmall.com.cn/tool/infra/wechat/order"
	"gitlab.richmall.com.cn/tool/infra/wechat/pay"
	"gitlab.richmall.com.cn/tool/infra/wechat/qr"
	"gitlab.richmall.com.cn/tool/infra/wechat/server"
	"gitlab.richmall.com.cn/tool/infra/wechat/subscribe"
	"gitlab.richmall.com.cn/tool/infra/wechat/template"
	"gitlab.richmall.com.cn/tool/infra/wechat/user"
)

// Wechat struct
type Wechat struct {
	Context *context.Context
}

// Config for user
type Config struct {
	AppID           string
	AppSecret       string
	Token           string
	EncodingAESKey  string
	PayMchID        string //支付 - 商户 ID
	PayNotifyURL    string //支付 - 接受微信支付结果通知的接口地址
	PayKey          string //支付 - 商户后台设置的支付 key
	Cache           cache.Cache
	AuthorizerAppId string //第三方公众号id
}

// NewWechat init
func NewWechat(cfg *Config) *Wechat {
	context := new(context.Context)
	copyConfigToContext(cfg, context)
	return &Wechat{context}
}

func copyConfigToContext(cfg *Config, context *context.Context) {
	context.AppID = cfg.AppID
	context.AppSecret = cfg.AppSecret
	context.Token = cfg.Token
	context.EncodingAESKey = cfg.EncodingAESKey
	context.PayMchID = cfg.PayMchID
	context.PayKey = cfg.PayKey
	context.PayNotifyURL = cfg.PayNotifyURL
	context.Cache = cfg.Cache
	context.AuthorizerAppId = cfg.AuthorizerAppId
	context.SetAccessTokenLock(new(sync.RWMutex))
	context.SetJsAPITicketLock(new(sync.RWMutex))
}

// GetServer 消息管理
func (wc *Wechat) GetServer(req *http.Request, writer http.ResponseWriter) *server.Server {
	wc.Context.Request = req
	wc.Context.Writer = writer
	return server.NewServer(wc.Context)
}

// GetAccessToken 获取access_token
func (wc *Wechat) GetAccessToken() (string, error) {
	return wc.Context.GetAccessToken()
}

// GetOauth oauth2网页授权
func (wc *Wechat) GetOauth() *oauth.Oauth {
	return oauth.NewOauth(wc.Context)
}

// GetMaterial 素材管理
func (wc *Wechat) GetMaterial() *material.Material {
	return material.NewMaterial(wc.Context)
}

// GetJs js-sdk配置
func (wc *Wechat) GetJs() *js.Js {
	return js.NewJs(wc.Context)
}

// GetMenu 菜单管理接口
func (wc *Wechat) GetMenu() *menu.Menu {
	return menu.NewMenu(wc.Context)
}

// GetUser 用户管理接口
func (wc *Wechat) GetUser() *user.User {
	return user.NewUser(wc.Context)
}

// GetTemplate 模板消息接口
func (wc *Wechat) GetTemplate() *template.Template {
	return template.NewTemplate(wc.Context)
}

// GetSubscribeNotice 订阅号通知接口
func (wc *Wechat) GetSubscribeNotice() *subscribe.Subscribe {
	return subscribe.NewSubscribe(wc.Context)
}

// GetManager 消息接口
func (wc *Wechat) GetManager() *message.Manager {
	return message.NewMessageManager(wc.Context)
}

// GetPay 返回支付消息的实例
func (wc *Wechat) GetPay() *pay.Pay {
	return pay.NewPay(wc.Context)
}

// GetQR 返回二维码的实例
func (wc *Wechat) GetQR() *qr.QR {
	return qr.NewQR(wc.Context)
}

// GetMProgram 获取小程序的实例
func (wc *Wechat) GetMProgram() *mprogram.MProgram {
	return mprogram.NewMProgram(wc.Context)
}

// GetThirdPlatform 第三方平台管理接口
func (wc *Wechat) GetThirdPlatform() *thirdplatform.ThirdPlatform {
	return thirdplatform.NewThirdPlatform(wc.Context)
}

// GetMptype 小程序类目管理接口
func (wc *Wechat) GetMptype() *mptype.Mptype {
	return mptype.NewMptype(wc.Context)
}

func (wc *Wechat) GetShipping() *order.Shipping {
	return order.NewShipping(wc.Context)
}
