package apis

import (
	"encoding/json"
	"net/url"
)

type ReqDeleteDepartment struct {
	Id       int    `json:"id"`
}

type ResDeleteDepartment struct {
	CommonResp
}

var _ urlValuer = ReqDeleteDepartment{}

func (x ReqDeleteDepartment) intoURLValues() url.Values {
	var vals map[string]interface{}
	jsonBytes, _ := json.Marshal(x)
	_ = json.Unmarshal(jsonBytes, &vals)

	var ret url.Values = make(map[string][]string)
	for k, v := range vals {
		ret.Add(k, StrVal(v))
	}
	return ret
}

var _ bodyer = ResDeleteDepartment{}

func (x ResDeleteDepartment) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecDeleteDepartment(req ReqDeleteDepartment) (ResDeleteDepartment, error) {
	var resp ResDeleteDepartment
	err := c.executeWXApiGet("/cgi-bin/department/delete", req, &resp, true)
	if err != nil {
		return ResDeleteDepartment{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResDeleteDepartment{}, bizErr
	}
	return resp, nil
}
