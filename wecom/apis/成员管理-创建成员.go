package apis

import (
	"encoding/json"
)

type ReqCreateUser struct {
	WecomUserId    string   `json:"userid"`
	Name           string   `json:"name"`
	Mobile         string   `json:"mobile"`
	Department     []int    `json:"department"`
	Email          string   `json:"email"`
	Enable         int      `json:"enable"`
	Position       string   `json:"position"`
}

type ResCreateUser struct {
	CommonResp
}

var _ bodyer = ReqCreateUser{}

func (x ReqCreateUser) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResCreateUser{}

func (x ResCreateUser) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecCreateUser(req ReqCreateUser) (ResCreateUser, error) {
	var resp ResCreateUser
	err := c.executeWXApiPost("/cgi-bin/user/create", req, &resp, true)
	if err != nil {
		return ResCreateUser{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResCreateUser{}, bizErr
	}
	return resp, nil
}
