package apis

import (
	"encoding/json"
)

type ReqUpdateUser struct {
	WecomUserId    string   `json:"userid"`
	Name           string   `json:"name"`
	Mobile         string   `json:"mobile"`
	Department     []int    `json:"department"`
	Email          string   `json:"email"`
	Enable         int      `json:"enable"`
	Position       string   `json:"position"`
}

type ResUpdateUser struct {
	CommonResp
}

var _ bodyer = ReqUpdateUser{}

func (x ReqUpdateUser) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResUpdateUser{}

func (x ResUpdateUser) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecUpdateUser(req ReqUpdateUser) (ResUpdateUser, error) {
	var resp ResUpdateUser
	err := c.executeWXApiPost("/cgi-bin/user/update", req, &resp, true)
	if err != nil {
		return ResUpdateUser{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResUpdateUser{}, bizErr
	}
	return resp, nil
}
