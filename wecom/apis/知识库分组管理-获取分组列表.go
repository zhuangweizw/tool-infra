package apis

import (
	"encoding/json"
)

type ReqKnowledgeListGroup struct {
	//Cursor  string `json:"cursor"`
	Limit   int    `json:"limit"`
	//GroupId string `json:"group_id"`
}

type ResKnowledgeListGroup struct {
	CommonResp
	NextCursor string      `json:"next_cursor"`
	HasMore    int         `json:"has_more"`
	GroupList  []GroupList `json:"group_list"`
}
type GroupList struct {
	GroupId   string `json:"group_id"`
	Name      string `json:"name"`
	IsDefault int    `json:"is_default"`
}

var _ bodyer = ReqKnowledgeListGroup{}

func (x ReqKnowledgeListGroup) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKnowledgeListGroup{}

func (x ResKnowledgeListGroup) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKnowledgeListGroup(req ReqKnowledgeListGroup) (ResKnowledgeListGroup, error) {
	var resp ResKnowledgeListGroup
	err := c.executeWXApiPost("/cgi-bin/kf/knowledge/list_group", req, &resp, true)
	if err != nil {
		return ResKnowledgeListGroup{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKnowledgeListGroup{}, bizErr
	}
	return resp, nil
}
