package utils

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

const (
	weixinJscodeUrl = "https://api.weixin.qq.com/sns/jscode2session"
)

type GetOpenIdResponse struct {
	Errcode    float64 `json:"errcode"`
	Errmsg     string  `json:"errmsg"`
	Openid     string  `json:"openid"`
	SessionKey string  `json:"session_key"`
}

func GetOpenId(appId string, secret string, jsCode string) (openid string, sessionKey string, err error) {
	url := fmt.Sprint(weixinJscodeUrl, "?appid=", appId, "&secret=", secret, "&js_code=", jsCode, "&grant_type=authorization_code")
	resp, _ := http.Post(url, "application/x-www-form-urlencoded", strings.NewReader(""))
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}
	var re GetOpenIdResponse
	json.Unmarshal(body, &re)
	if re.Errcode > 0 {
		return "", "", fmt.Errorf(re.Errmsg)
	}
	return re.Openid, re.SessionKey, nil
}
