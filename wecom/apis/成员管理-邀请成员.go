package apis

import (
	"encoding/json"
)

type ReqUatchInvite struct {
	User    []string   `json:"user"`
}

type ResUatchInvite struct {
	CommonResp
}

var _ bodyer = ReqUatchInvite{}

func (x ReqUatchInvite) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResUatchInvite{}

func (x ResUatchInvite) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecUatchInvite(req ReqUatchInvite) (ResUatchInvite, error) {
	var resp ResUatchInvite
	err := c.executeWXApiPost("/cgi-bin/batch/invite", req, &resp, true)
	if err != nil {
		return ResUatchInvite{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResUatchInvite{}, bizErr
	}
	return resp, nil
}
