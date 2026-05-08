package apis

import (
	"encoding/json"
)

type ReqKfAccountUpdate struct {
	OpenKfid string `json:"open_kfid"`
	Name     string `json:"name"`
	MediaId  string `json:"media_id"`
}

type ResKfAccountUpdate struct {
	CommonResp
}

var _ bodyer = ReqKfAccountUpdate{}

func (x ReqKfAccountUpdate) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKfAccountUpdate{}

func (x ResKfAccountUpdate) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKfAccountUpdate(req ReqKfAccountUpdate) (ResKfAccountUpdate, error) {
	var resp ResKfAccountUpdate
	err := c.executeWXApiPost("/cgi-bin/kf/account/update", req, &resp, true)
	if err != nil {
		return ResKfAccountUpdate{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKfAccountUpdate{}, bizErr
	}
	return resp, nil
}
