package apis

import (
	"encoding/json"
)

type ReqDelKfServicer struct {
	OpenKfid string `json:"open_kfid"`
	UseridList    []string `json:"userid_list"`
}

type ResDelKfServicer struct {
	CommonResp
	DelResultList []DelResultList `json:"result_list"`
}
type DelResultList struct {
	Userid string `json:"userid"`
	CommonResp
}

var _ bodyer = ReqDelKfServicer{}

func (x ReqDelKfServicer) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResDelKfServicer{}

func (x ResDelKfServicer) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecDelKfServicer(req ReqDelKfServicer) (ResDelKfServicer, error) {
	var resp ResDelKfServicer
	err := c.executeWXApiPost("/cgi-bin/kf/servicer/del", req, &resp, true)
	if err != nil {
		return ResDelKfServicer{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResDelKfServicer{}, bizErr
	}
	return resp, nil
}
