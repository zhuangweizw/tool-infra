package apis

import (
	"encoding/json"
	"net/url"
)

type ReqKfServicerList struct {
	OpenKfid string `json:"open_kfid"`
}

type ResKfServicerList struct {
	CommonResp
	ServicerList []ServicerList `json:"servicer_list"`
}
type ServicerList struct {
	Userid string `json:"userid"`
	Status int    `json:"status"`
}

var _ urlValuer = ReqKfServicerList{}

func (x ReqKfServicerList) intoURLValues() url.Values {
	var vals map[string]interface{}
	jsonBytes, _ := json.Marshal(x)
	_ = json.Unmarshal(jsonBytes, &vals)

	var ret url.Values = make(map[string][]string)
	for k, v := range vals {
		ret.Add(k, StrVal(v))
	}
	return ret
}
var _ bodyer = ResKfServicerList{}

func (x ResKfServicerList) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKfServicerList(req ReqKfServicerList) (ResKfServicerList, error) {
	var resp ResKfServicerList
	err := c.executeWXApiGet("/cgi-bin/kf/servicer/list", req, &resp, true)
	if err != nil {
		return ResKfServicerList{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKfServicerList{}, bizErr
	}
	return resp, nil
}
