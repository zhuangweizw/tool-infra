package apis

import (
	"encoding/json"
)

type ReqDelKfAccount struct {
	OpenKfid string `json:"open_kfid"`
}

type ResDelKfAccount struct {
	CommonResp
}

var _ bodyer = ReqDelKfAccount{}

func (x ReqDelKfAccount) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResDelKfAccount{}

func (x ResDelKfAccount) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecDelKfAccount(req ReqDelKfAccount) (ResDelKfAccount, error) {
	var resp ResDelKfAccount
	err := c.executeWXApiPost("/cgi-bin/kf/account/del", req, &resp, true)
	if err != nil {
		return ResDelKfAccount{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResDelKfAccount{}, bizErr
	}
	return resp, nil
}
