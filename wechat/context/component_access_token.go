package context

import (
	"encoding/json"
	"fmt"
	"github.com/sirupsen/logrus"
	"gitlab.richmall.com.cn/tool/infra/cache"
	"gitlab.richmall.com.cn/tool/infra/wechat/util"
	"strconv"
	"time"
)

const (
	componentAccessTokenURL = "https://api.weixin.qq.com/cgi-bin/component/api_component_token"
	getPreCodeURL           = "https://api.weixin.qq.com/cgi-bin/component/api_create_preauthcode?component_access_token=%s"
	queryAuthURL            = "https://api.weixin.qq.com/cgi-bin/component/api_query_auth?component_access_token=%s"
	refreshTokenURL         = "https://api.weixin.qq.com/cgi-bin/component/api_authorizer_token?component_access_token=%s"
	getComponentInfoURL     = "https://api.weixin.qq.com/cgi-bin/component/api_get_authorizer_info?component_access_token=%s"
	getComponentConfigURL   = "https://api.weixin.qq.com/cgi-bin/component/api_get_authorizer_option?component_access_token=%s"
)

// ComponentAccessToken 第三方平台
type ComponentAccessToken struct {
	AccessToken string `json:"component_access_token"`
	ExpiresIn   int64  `json:"expires"`
}

// GetComponentAccessToken 获取 ComponentAccessToken
func (ctx *Context) GetComponentAccessToken() (string, error) {
	accessTokenCacheKey := fmt.Sprintf("component_%s", ctx.AppID)
	val := cache.Get(accessTokenCacheKey)
	if val == nil {
		return "", fmt.Errorf("cann't get component access token")
	}
	var value ComponentAccessToken
	json.Unmarshal(val, &value)
	return value.AccessToken, nil
}

// SetComponentAccessToken 通过component_verify_ticket 获取 ComponentAccessToken
func (ctx *Context) SetComponentAccessToken(verifyTicket string) (*ComponentAccessToken, error) {
	body := map[string]string{
		"component_appid":         ctx.AppID,
		"component_appsecret":     ctx.AppSecret,
		"component_verify_ticket": verifyTicket,
	}
	respBody, err := util.PostJSON(componentAccessTokenURL, body)
	if err != nil {
		return nil, err
	}
	at := ComponentAccessToken{}
	logrus.Warnf(string(respBody))
	rBody := make(map[string]interface{})
	if err := json.Unmarshal(respBody, &rBody); err != nil {
		return nil, err
	}
	if rBody["errcode"] != nil {
		logrus.Errorf("刷新component_access_token错误:%+v,%+v", rBody["errcode"], rBody["errmsg"])
		return nil, fmt.Errorf("刷新component_access_token错误")
	}
	at.AccessToken = rBody["component_access_token"].(string)
	expires, err := strconv.ParseInt(fmt.Sprint(rBody["expires_in"]), 10, 64)
	if err != nil {
		return nil, err
	}
	at.ExpiresIn = time.Now().Unix() + expires - 900
	accessTokenCacheKey := fmt.Sprintf("component_%s", ctx.AppID)
	cache.Set(accessTokenCacheKey, at, expires)
	return &at, nil
}

// GetPreCode 获取预授权码
func (ctx *Context) GetPreCode() (string, error) {
	cat, err := ctx.GetComponentAccessToken()
	if err != nil {
		return "", err
	}
	req := map[string]string{
		"component_appid": ctx.AppID,
	}
	uri := fmt.Sprintf(getPreCodeURL, cat)
	body, err := util.PostJSON(uri, req)
	if err != nil {
		return "", err
	}

	var ret struct {
		PreCode string `json:"pre_auth_code"`
	}
	if err := json.Unmarshal(body, &ret); err != nil {
		return "", err
	}

	return ret.PreCode, nil
}

// ID 微信返回接口中各种类型字段
type ID struct {
	ID int `json:"id"`
}

// AuthBaseInfo 授权的基本信息
type AuthBaseInfo struct {
	AuthrAccessToken
	FuncInfo []AuthFuncInfo `json:"func_info"`
}

// AuthFuncInfo 授权的接口内容
type AuthFuncInfo struct {
	FuncscopeCategory ID `json:"funcscope_category"`
}

// AuthrAccessToken 授权方AccessToken
type AuthrAccessToken struct {
	Appid        string `json:"authorizer_appid"`
	AccessToken  string `json:"authorizer_access_token"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"authorizer_refresh_token"`
}

// QueryAuthCode 使用授权码换取公众号或小程序的接口调用凭据和授权信息
func (ctx *Context) QueryAuthCode(authCode string) (*AuthBaseInfo, error) {
	cat, err := ctx.GetComponentAccessToken()
	if err != nil {
		return nil, err
	}

	req := map[string]string{
		"component_appid":    ctx.AppID,
		"authorization_code": authCode,
	}
	uri := fmt.Sprintf(queryAuthURL, cat)
	body, err := util.PostJSON(uri, req)
	if err != nil {
		return nil, err
	}

	var ret struct {
		Info    *AuthBaseInfo `json:"authorization_info"`
		Errcode int           `json:"errcode"`
		Errmsg  string        `json:"errmsg"`
	}

	if err := json.Unmarshal(body, &ret); err != nil {
		return nil, err
	}

	if ret.Errcode > 0 {
		return nil, fmt.Errorf("授权码错误:%+v,%+v", ret.Errcode, ret.Errmsg)
	}

	//缓存refresh_token,不会过期，除非重新授权
	authrRefreshTokenKey := "authorizer_refresh_token_" + ret.Info.Appid
	cache.Set(authrRefreshTokenKey, ret.Info.RefreshToken, 0)

	//缓存access_token
	authrTokenKey := "authorizer_" + ret.Info.Appid
	at := AuthorizerAccessToken{
		AccessToken: ret.Info.AccessToken,
		ExpiresIn:   ret.Info.ExpiresIn,
	}
	cache.Set(authrTokenKey, at, ret.Info.ExpiresIn)

	return ret.Info, nil
}

// AuthorizerAccessToken 第三方公众号
type AuthorizerAccessToken struct {
	AccessToken string `json:"authorizer_access_token"`
	ExpiresIn   int64  `json:"expires"`
}

// RefreshAuthrToken 获取（刷新）授权公众号或小程序的接口调用凭据（令牌）
func (ctx *Context) RefreshAuthrToken(appid, refreshToken string) (*AuthorizerAccessToken, error) {
	cat, err := ctx.GetComponentAccessToken()
	if err != nil {
		return nil, err
	}

	req := map[string]string{
		"component_appid":          ctx.AppID,
		"authorizer_appid":         appid,
		"authorizer_refresh_token": refreshToken,
	}
	uri := fmt.Sprintf(refreshTokenURL, cat)
	body, err := util.PostJSON(uri, req)
	if err != nil {
		return nil, err
	}
	at := AuthorizerAccessToken{}
	rBody := make(map[string]interface{})
	if err := json.Unmarshal(body, &rBody); err != nil {
		return nil, err
	}
	if rBody["errcode"] != nil {
		logrus.Errorf("刷新authorizer_access_token错误:%+v,%+v", rBody["errcode"], rBody["errmsg"])
		return nil, fmt.Errorf("刷新authorizer_access_token错误")
	}
	at.AccessToken = rBody["authorizer_access_token"].(string)
	expires, err := strconv.ParseInt(fmt.Sprint(rBody["expires_in"]), 10, 64)
	if err != nil {
		return nil, err
	}
	at.ExpiresIn = time.Now().Unix() + expires - 900

	authrTokenKey := "authorizer_" + appid
	cache.Set(authrTokenKey, at, expires)
	return &at, nil
}

// GetAuthrAccessToken 获取授权方AccessToken
func (ctx *Context) GetAuthrAccessToken(appid string) (string, error) {
	authrTokenKey := "authorizer_" + appid
	val := cache.Get(authrTokenKey)
	if val == nil {
		return "", fmt.Errorf("cannot get authorizer %s access token", appid)
	}
	var value AuthorizerAccessToken
	json.Unmarshal(val, &value)
	return value.AccessToken, nil
}

// AuthorizerInfo 授权方详细信息
type AuthorizerInfo struct {
	NickName        string `json:"nick_name"`
	HeadImg         string `json:"head_img"`
	ServiceTypeInfo ID     `json:"service_type_info"`
	VerifyTypeInfo  ID     `json:"verify_type_info"`
	UserName        string `json:"user_name"`
	PrincipalName   string `json:"principal_name"`
	BusinessInfo    struct {
		OpenStore string `json:"open_store"`
		OpenScan  string `json:"open_scan"`
		OpenPay   string `json:"open_pay"`
		OpenCard  string `json:"open_card"`
		OpenShake string `json:"open_shake"`
	}
	Alias     string `json:"alias"`
	QrcodeURL string `json:"qrcode_url"`
}

// GetAuthrInfo 获取授权方的帐号基本信息
func (ctx *Context) GetAuthrInfo(appid string) (*AuthorizerInfo, *AuthBaseInfo, error) {
	cat, err := ctx.GetComponentAccessToken()
	if err != nil {
		return nil, nil, err
	}

	req := map[string]string{
		"component_appid":  ctx.AppID,
		"authorizer_appid": appid,
	}

	uri := fmt.Sprintf(getComponentInfoURL, cat)
	body, err := util.PostJSON(uri, req)
	if err != nil {
		return nil, nil, err
	}

	var ret struct {
		AuthorizerInfo    *AuthorizerInfo `json:"authorizer_info"`
		AuthorizationInfo *AuthBaseInfo   `json:"authorization_info"`
	}
	if err := json.Unmarshal(body, &ret); err != nil {
		return nil, nil, err
	}

	return ret.AuthorizerInfo, ret.AuthorizationInfo, nil
}
