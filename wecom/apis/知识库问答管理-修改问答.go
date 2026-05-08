package apis

import (
	"encoding/json"
)

type ReqKnowledgeModIntent struct {
	IntentId string `json:"intent_id"`
	Question         Question         `json:"question"`
	SimilarQuestions SimilarQuestions `json:"similar_questions"`
	Answers          []Answers        `json:"answers"`
}

type ResKnowledgeModIntent struct {
	CommonResp
}

var _ bodyer = ReqKnowledgeModIntent{}

func (x ReqKnowledgeModIntent) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKnowledgeModIntent{}

func (x ResKnowledgeModIntent) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKnowledgeModIntent(req ReqKnowledgeModIntent) (ResKnowledgeModIntent, error) {
	var resp ResKnowledgeModIntent
	err := c.executeWXApiPost("/cgi-bin/kf/knowledge/mod_intent", req, &resp, true)
	if err != nil {
		return ResKnowledgeModIntent{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
	}
	return resp, nil
}
