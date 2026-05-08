package apis

import (
	"encoding/json"
)

/*
当微信客户处于“新接入待处理”或“由智能助手接待”状态下，可调用该接口给用户发送消息。
注意仅当微信客户在主动发送消息给客服后的48小时内，企业可发送消息给客户，最多可发送5条消息；若用户继续发送消息，企业可再次下发消息。
支持发送消息类型：文本、图片、语音、视频、文件、图文、小程序、菜单消息、地理位置。
目前该接口允许下发消息条数和下发时限如下：

用户动作	允许下发条数限制	下发时限
用户发送消息	5条	48 小时
*/

//文本消息
type ReqKfSendMsgText struct {
	Touser string `json:"touser"`//指定接收消息的客户UserID
	OpenKfid string `json:"open_kfid"`//指定发送消息的客服账号ID
	MsgId   string `json:"msg_id"`//消息ID。如果请求参数指定了msgid，则原样返回，否则系统自动生成并返回。	//不多于32字节	//字符串取值范围(正则表达式)：[0-9a-zA-Z_-]*
	Msgtype string `json:"msgtype"` //消息类型，此时固定为：text
	Text    struct {
		Content string `json:"content"`//消息内容，最长不超过2048个字节
	} `json:"text"`
}

type ResKfSendMsg struct {
	CommonResp
	Msgid string `json:"msgid"` //消息id
}

var _ bodyer = ReqKfSendMsgText{}

func (x ReqKfSendMsgText) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKfSendMsg{}

func (x ResKfSendMsg) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKfSendMsgText(req ReqKfSendMsgText) (ResKfSendMsg, error) {
	req.Msgtype = "text"
	var resp ResKfSendMsg
	err := c.executeWXApiPost("/cgi-bin/kf/send_msg", req, &resp, true)
	if err != nil {
		return ResKfSendMsg{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKfSendMsg{}, bizErr
	}
	return resp, nil
}
