package apis

import (
	"encoding/json"
)

type ReqCreateDepartment struct {
	Name     string `json:"name"`
	//NameEn   string `json:"name_en"`
	Parentid int    `json:"parentid"`
}

type ResCreateDepartment struct {
	CommonResp
	Id int    `json:"id"`
}

var _ bodyer = ReqCreateDepartment{}

func (x ReqCreateDepartment) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResCreateDepartment{}

func (x ResCreateDepartment) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecCreateDepartment(req ReqCreateDepartment) (ResCreateDepartment, error) {
	var resp ResCreateDepartment
	err := c.executeWXApiPost("/cgi-bin/department/create", req, &resp, true)
	if err != nil {
		return ResCreateDepartment{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResCreateDepartment{}, bizErr
	}
	return resp, nil
}
