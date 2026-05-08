package apis

import (
	"encoding/json"
)

type ReqKnowledgeDelGroup struct {
	GroupId string `json:"group_id"`
}

type ResKnowledgeDelGroup struct {
	CommonResp
}

var _ bodyer = ReqKnowledgeDelGroup{}

func (x ReqKnowledgeDelGroup) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKnowledgeDelGroup{}

func (x ResKnowledgeDelGroup) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKnowledgeDelGroup(req ReqKnowledgeDelGroup) (ResKnowledgeDelGroup, error) {
	var resp ResKnowledgeDelGroup
	err := c.executeWXApiPost("/cgi-bin/kf/knowledge/del_group", req, &resp, true)
	if err != nil {
		return ResKnowledgeDelGroup{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKnowledgeDelGroup{}, bizErr
	}
	return resp, nil
}
