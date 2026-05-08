package apis

import (
	"encoding/json"
)

type ReqKnowledgeAddIntent struct {
	Name             string           `json:"name"`
	GroupId          string           `json:"group_id"`
	Question         Question         `json:"question"`
	SimilarQuestions SimilarQuestions `json:"similar_questions"`
	Answers          []Answers        `json:"answers"`
}
type Question struct {
	Text QText `json:"text"`
}
type QText struct {
	Content string `json:"content"`
}
type SimilarQuestions struct {
	Items []Sitems `json:"items"`
}
type Sitems struct {
	Text Stext `json:"text"`
}
type Stext struct {
	Content string `json:"content"`
}
type Answers struct {
	Text        Atext         `json:"text"`
	Attachments []Attachments `json:"attachments"`
}
type Atext struct {
	Content string `json:"content"`
}
type Attachments struct {
	Msgtype     string       `json:"msgtype"`
	Image       Aimage       `json:"image"`
	Video       Avideo       `json:"video"`
	Link        Alink        `json:"link"`
	Miniprogram Aminiprogram `json:"miniprogram"`
}
type Aimage struct {
	MediaId string `json:"media_id"`
	Name    string `json:"name"`
}
type Avideo struct {
	MediaId string `json:"media_id"`
}
type Alink struct {
	Title  string `json:"title"`
	PicUrl string `json:"pic_url"`
	Desc   string `json:"desc"`
	Url    string `json:"url"`
}
type Aminiprogram struct {
	Title        string `json:"title"`
	ThumbMediaId string `json:"thumb_media_id"`
	Appid        string `json:"appid"`
	Pagepath     string `json:"pagepath"`
}

type ResKnowledgeAddIntent struct {
	CommonResp
	IntentId string `json:"intent_id"`
}

var _ bodyer = ReqKnowledgeAddIntent{}

func (x ReqKnowledgeAddIntent) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKnowledgeAddIntent{}

func (x ResKnowledgeAddIntent) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKnowledgeAddIntent(req ReqKnowledgeAddIntent) (ResKnowledgeAddIntent, error) {
	var resp ResKnowledgeAddIntent
	err := c.executeWXApiPost("/cgi-bin/kf/knowledge/add_intent", req, &resp, true)
	if err != nil {
		return ResKnowledgeAddIntent{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKnowledgeAddIntent{}, bizErr
	}
	return resp, nil
}
