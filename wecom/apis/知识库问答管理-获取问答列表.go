package apis

import (
	"encoding/json"
)

type ReqKnowledgeListIntent struct {
	//Cursor   string `json:"cursor"`
	Limit int `json:"limit"`
	//GroupId  string `json:"group_id"`
	IntentId string `json:"intent_id"`
}

type ResKnowledgeListIntent struct {
	CommonResp
	NextCursor string       `json:"next_cursor"`
	HasMore    int          `json:"has_more"`
	IntentList []IntentList `json:"intent_list"`
}
type IntentList struct {
	GroupId  string    `json:"group_id"`
	IntentId string    `json:"intent_id"`
	Question Lquestion `json:"question"`
}
type Lquestion struct {
	Text             QText            `json:"text"`
	SimilarQuestions SimilarQuestions `json:"similar_questions"`
	Answers          []Answers        `json:"answers"`
}

var _ bodyer = ReqKnowledgeListIntent{}

func (x ReqKnowledgeListIntent) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKnowledgeListIntent{}

func (x ResKnowledgeListIntent) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKnowledgeListIntent(req ReqKnowledgeListIntent) (ResKnowledgeListIntent, error) {
	var resp ResKnowledgeListIntent
	err := c.executeWXApiPost("/cgi-bin/kf/knowledge/list_intent", req, &resp, true)
	if err != nil {
		return ResKnowledgeListIntent{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKnowledgeListIntent{}, bizErr
	}
	return resp, nil
}
