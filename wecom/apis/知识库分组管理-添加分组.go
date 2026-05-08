package apis

import (
	"encoding/json"
)

type ReqKnowledgeAddGroup struct {
	Name string `json:"name"`
}

type ResKnowledgeAddGroup struct {
	CommonResp
	GroupId string `json:"group_id"`
}

var _ bodyer = ReqKnowledgeAddGroup{}

func (x ReqKnowledgeAddGroup) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKnowledgeAddGroup{}

func (x ResKnowledgeAddGroup) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKnowledgeAddGroup(req ReqKnowledgeAddGroup) (ResKnowledgeAddGroup, error) {
	var resp ResKnowledgeAddGroup
	err := c.executeWXApiPost("/cgi-bin/kf/knowledge/add_group", req, &resp, true)
	if err != nil {
		return ResKnowledgeAddGroup{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKnowledgeAddGroup{}, bizErr
	}
	return resp, nil
}
