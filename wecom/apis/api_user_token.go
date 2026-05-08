package apis

import (
	"encoding/json"
)

// 自动生成的文件, 生成方式: make api doc=微信文档地址url
// 可自行修改生成的文件,以满足开发需求

// ReqGetSelfTokenService 获取服务商凭证请求
// 文档：https://developer.work.weixin.qq.com/document/path/90664#获取通讯录凭证
type ReqGetUserTokenService struct {
	// Corpid 服务商的corpid，必填
	Corpid string `json:"corpid"`
	// ProviderSecret 服务商的secret，在服务商管理后台可见，必填
	Corpsecret string `json:"corpsecret"`
}

var _ bodyer = ReqGetUserTokenService{}

func (x ReqGetUserTokenService) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// RespGetProviderTokenService 获取服务商凭证响应
// 文档：https://developer.work.weixin.qq.com/document/path/91200#获取服务商凭证
type RespGetUserTokenService struct {
	CommonResp

	ExpiresIn   int    `json:"expires_in"`
	AccessToken string `json:"access_token"`
}

var _ bodyer = RespGetUserTokenService{}

func (x RespGetUserTokenService) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ExecGetProviderTokenService 获取服务商凭证
// 文档：https://developer.work.weixin.qq.com/document/path/91200#获取服务商凭证
func (c *ApiClient) ExecGetUserTokenService(req ReqGetUserTokenService) (RespGetUserTokenService, error) {
	var resp RespGetUserTokenService
	err := c.executeWXApiPost("/cgi-bin/gettoken", req, &resp, false)
	if err != nil {
		return RespGetUserTokenService{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return RespGetUserTokenService{}, bizErr
	}
	return resp, nil
}
