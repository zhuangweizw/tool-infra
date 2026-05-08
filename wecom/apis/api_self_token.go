package apis

import (
	"encoding/json"
)

// 自动生成的文件, 生成方式: make api doc=微信文档地址url
// 可自行修改生成的文件,以满足开发需求

// ReqGetSelfTokenService 获取服务商凭证请求
// 文档：https://developer.work.weixin.qq.com/document/path/90664#获取服务商凭证
type ReqGetSelfTokenService struct {
	// Corpid 服务商的corpid，必填
	Corpid string `json:"corpid"`
	// ProviderSecret 服务商的secret，在服务商管理后台可见，必填
	Corpsecret string `json:"corpsecret"`
}

var _ bodyer = ReqGetSelfTokenService{}

func (x ReqGetSelfTokenService) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// RespGetProviderTokenService 获取服务商凭证响应
// 文档：https://developer.work.weixin.qq.com/document/path/91200#获取服务商凭证
type RespGetSelfTokenService struct {
	CommonResp
	ExpiresIn   int    `json:"expires_in"`
	AccessToken string `json:"access_token"`
}

var _ bodyer = RespGetSelfTokenService{}

func (x RespGetSelfTokenService) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ExecGetProviderTokenService 获取服务商凭证
// 文档：https://developer.work.weixin.qq.com/document/path/91200#获取服务商凭证
func (c *ApiClient) ExecGetSelfTokenService(req ReqGetSelfTokenService) (RespGetSelfTokenService, error) {
	var resp RespGetSelfTokenService
	err := c.executeWXApiPost("/cgi-bin/gettoken", req, &resp, false)
	if err != nil {
		return RespGetSelfTokenService{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return RespGetSelfTokenService{}, bizErr
	}
	return resp, nil
}
