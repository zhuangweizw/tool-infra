package apis

import (
	"encoding/json"
)

type ReqUpdateDepartment struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	//NameEn   string `json:"name_en"`
	Parentid int    `json:"parentid"`
	//Order    int    `json:"order"`
}

type ResUpdateDepartment struct {
	CommonResp
}

var _ bodyer = ReqUpdateDepartment{}

func (x ReqUpdateDepartment) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResUpdateDepartment{}

func (x ResUpdateDepartment) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecUpdateDepartment(req ReqUpdateDepartment) (ResUpdateDepartment, error) {
	var resp ResUpdateDepartment
	err := c.executeWXApiPost("/cgi-bin/department/update", req, &resp, true)
	if err != nil {
		return ResUpdateDepartment{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResUpdateDepartment{}, bizErr
	}
	return resp, nil
}
