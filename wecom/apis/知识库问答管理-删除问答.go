package apis

import (
	"encoding/json"
)

type ReqKnowledgeDelIntent struct {
	IntentId string `json:"intent_id"`
}

type ResKnowledgeDelIntent struct {
	CommonResp
}

var _ bodyer = ReqKnowledgeDelIntent{}

func (x ReqKnowledgeDelIntent) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKnowledgeDelIntent{}

func (x ResKnowledgeDelIntent) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKnowledgeDelIntent(req ReqKnowledgeDelIntent) (ResKnowledgeDelIntent, error) {
	var resp ResKnowledgeDelIntent
	err := c.executeWXApiPost("/cgi-bin/kf/knowledge/del_intent", req, &resp, true)
	if err != nil {
		return ResKnowledgeDelIntent{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKnowledgeDelIntent{}, bizErr
	}
	return resp, nil
}
