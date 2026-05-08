package apis

import (
	"encoding/json"
)

type ReqAddAccount struct {
	Name    string `json:"name"`
	MediaId string `json:"media_id"`
}

type ResAddAccount struct {
	CommonResp
	OpenKfid string `json:"open_kfid"`
}

var _ bodyer = ReqAddAccount{}

func (x ReqAddAccount) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResAddAccount{}

func (x ResAddAccount) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecAddAccount(req ReqAddAccount) (ResAddAccount, error) {
	var resp ResAddAccount
	err := c.executeWXApiPost("/cgi-bin/kf/account/add", req, &resp, true)
	if err != nil {
		return ResAddAccount{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResAddAccount{}, bizErr
	}
	return resp, nil
}
