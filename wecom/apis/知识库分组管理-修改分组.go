package apis

import (
	"encoding/json"
)

type ReqKnowledgeModGroup struct {
	GroupId string `json:"group_id"`
	Name    string `json:"name"`
}

type ResKnowledgeModGroup struct {
	CommonResp
}

var _ bodyer = ReqKnowledgeModGroup{}

func (x ReqKnowledgeModGroup) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKnowledgeModGroup{}

func (x ResKnowledgeModGroup) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKnowledgeModGroup(req ReqKnowledgeModGroup) (ResKnowledgeModGroup, error) {
	var resp ResKnowledgeModGroup
	err := c.executeWXApiPost("/cgi-bin/kf/knowledge/mod_group", req, &resp, true)
	if err != nil {
		return ResKnowledgeModGroup{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKnowledgeModGroup{}, bizErr
	}
	return resp, nil
}
