package apis

import (
	"encoding/json"
)

/*
1. 若scene非空，返回的客服链接开发者可拼接scene_param=SCENE_PARAM参数使用，用户进入会话事件会将SCENE_PARAM原样返回。其中SCENE_PARAM需要urlencode，且encode前的原始长度不能超过128字节。
如 https://work.weixin.qq.com/kf/kfcbf8f8d07ac7215f?enc_scene=ENCGFSDF567DF&scene_param=a%3D1%26b%3D2
2. 历史调用接口返回的客服链接（包含encScene=XXX参数），不支持scene_param参数。
3. 返回的客服链接，不能修改或复制参数到其他链接使用。否则进入会话事件参数校验不通过，导致无法回调。
*/
type ReqAddContactWay struct {
	OpenKfid string `json:"open_kfid"` //客服账号ID
	Scene    string `json:"scene"`     //场景值，字符串类型，由开发者自定义。	不多于32字节	字符串取值范围(正则表达式)：[0-9a-zA-Z_-]*
}

type ResAddContactWay struct {
	CommonResp
	Url string `json:"url"`
}

var _ bodyer = ReqAddContactWay{}

func (x ReqAddContactWay) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResAddContactWay{}

func (x ResAddContactWay) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecAddContactWay(req ReqAddContactWay) (ResAddContactWay, error) {
	var resp ResAddContactWay
	err := c.executeWXApiPost("/cgi-bin/kf/add_contact_way", req, &resp, true)
	if err != nil {
		return ResAddContactWay{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResAddContactWay{}, bizErr
	}
	return resp, nil
}
