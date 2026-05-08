package apis

import (
	"encoding/json"
)

type ReqKfAccountList struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
}

type ResKfAccountList struct {
	CommonResp
	AccountList []AccountList `json:"account_list"`
}
type AccountList struct {
	OpenKfid        string `json:"open_kfid"`
	Name            string `json:"name"`
	Avatar          string `json:"avatar"`
	ManagePrivilege bool   `json:"manage_privilege"`
}

var _ bodyer = ReqKfAccountList{}

func (x ReqKfAccountList) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKfAccountList{}

func (x ResKfAccountList) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKfAccountList(req ReqKfAccountList) (ResKfAccountList, error) {
	var resp ResKfAccountList
	err := c.executeWXApiPost("/cgi-bin/kf/account/list", req, &resp, true)
	if err != nil {
		return ResKfAccountList{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKfAccountList{}, bizErr
	}
	return resp, nil
}
