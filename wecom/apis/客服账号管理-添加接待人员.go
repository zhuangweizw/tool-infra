package apis

import (
	"encoding/json"
)

type ReqAddKfServicer struct {
	OpenKfid string `json:"open_kfid"`
	UseridList    []string `json:"userid_list"`
}

type ResAddKfServicer struct {
	CommonResp
	AddResultList []AddResultList `json:"result_list"`
}
type AddResultList struct {
	Userid string `json:"userid"`
	CommonResp
}

var _ bodyer = ReqAddKfServicer{}

func (x ReqAddKfServicer) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResAddKfServicer{}

func (x ResAddKfServicer) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecAddKfServicer(req ReqAddKfServicer) (ResAddKfServicer, error) {
	var resp ResAddKfServicer
	err := c.executeWXApiPost("/cgi-bin/kf/servicer/add", req, &resp, true)
	if err != nil {
		return ResAddKfServicer{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResAddKfServicer{}, bizErr
	}
	return resp, nil
}
