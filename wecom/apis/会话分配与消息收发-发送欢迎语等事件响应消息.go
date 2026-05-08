package apis

import (
	"encoding/json"
)

/*
「进入会话事件」响应消息：
如果满足通过API下发欢迎语条件（条件为：用户在过去48小时里未收过欢迎语，且未向客服发过消息），则用户进入会话事件会额外返回一个welcome_code，开发者以此为凭据调用接口（填到该接口code参数），即可向客户发送客服欢迎语。
*/

//文本消息
type ReqKfSendMsgOnEventText struct {
	Code string `json:"code"` //事件响应消息对应的code。通过事件回调下发，仅可使用一次。
	MsgId   string `json:"msg_id"`//消息ID。如果请求参数指定了msgid，则原样返回，否则系统自动生成并返回。	//不多于32字节	//字符串取值范围(正则表达式)：[0-9a-zA-Z_-]*
	Msgtype string `json:"msgtype"` //消息类型。对不同的msgtype，有相应的结构描述，详见消息类型
	Text    struct {
		Content string `json:"content"`
	} `json:"text"`
}

//菜单消息
//todo

type ResKfSendMsgOnEvent struct {
	CommonResp
	Msgid string `json:"msgid"` //消息id
}

var _ bodyer = ReqKfSendMsgOnEventText{}

func (x ReqKfSendMsgOnEventText) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKfSendMsgOnEvent{}

func (x ResKfSendMsgOnEvent) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKfSendMsgOnEventText(req ReqKfSendMsgOnEventText) (ResKfSendMsgOnEvent, error) {
	var resp ResKfSendMsgOnEvent
	err := c.executeWXApiPost("/cgi-bin/kf/send_msg_on_event", req, &resp, true)
	if err != nil {
		return ResKfSendMsgOnEvent{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKfSendMsgOnEvent{}, bizErr
	}
	return resp, nil
}
