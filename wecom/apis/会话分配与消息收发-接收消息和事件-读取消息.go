package apis

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
)

type ReqKfSyncMsg struct {
	Cursor      string `json:"cursor"`
	Token       string `json:"token"`
	Limit       uint32 `json:"limit"`
	VoiceFormat uint32 `json:"voice_format"`
	OpenKfid    string `json:"open_kfid"`
}

type ResKfSyncMsg struct {
	CommonResp
	NextCursor string        `json:"next_cursor"` //下次调用带上该值，则从当前的位置继续往后拉，以实现增量拉取。	强烈建议对该字段入库保存，每次请求读取带上，请求结束后更新。避免因意外丢，导致必须从头开始拉取，引起消息延迟。
	HasMore    uint32        `json:"has_more"`    //是否还有更多数据。0-否；1-是。不能通过判断msg_list是否空来停止拉取，可能会出现has_more为1，而msg_list为空的情况
	MsgList    []KfMsgCommon `json:"msg_list"`
}

// 公共消息体结构
type KfMsgCommon struct {
	Msgid          string `json:"msgid"`
	OpenKfid       string `json:"open_kfid"`       //客服账号ID（msgtype为event，该字段不返回）
	ExternalUserid string `json:"external_userid"` //客户UserID（msgtype为event，该字段不返回）
	SendTime       uint64 `json:"send_time"`       //消息发送时间
	Origin         uint32 `json:"origin"`          //消息来源。3-微信客户发送的消息 4-系统推送的事件消息 5-接待人员在企业微信客户端发送的消息
	ServicerUserid string `json:"servicer_userid"` //从企业微信给客户发消息的接待人员userid（即仅origin为5才返回；msgtype为event，该字段不返回）
	Msgtype        string `json:"msgtype"`
	//Text           Text   `json:"text"`
	//Image          Image  `json:"image"`
}

type KfMsgEvent struct {
	KfMsgCommon
	Event Event `json:"event"`
}

type Text struct {
	Content string `json:"content"`
	MenuId  string `json:"menu_id"`
}

type Image struct {
	MediaId string `json:"media_id"`
}

type Event struct {
	EventType string `json:"event_type"` //用户进入会话事件enter_session 消息发送失败事件msg_send_fail
}

// 用户进入会话事件enter_session
type KfMsgEventEnterSession struct {
	KfMsgCommon
	Event struct {
		EventType      string `json:"event_type"`      //用户进入会话事件enter_session
		OpenKfid       string `json:"open_kfid"`       //客服账号ID
		ExternalUserid string `json:"external_userid"` //客户UserID
		Scene          string `json:"scene"`           //进入会话的场景值，获取客服账号链接开发者自定义的场景值
		SceneParam     string `json:"scene_param"`     //进入会话的自定义参数，获取客服账号链接返回的url，开发者按规范拼接的scene_param参数
		WelcomeCode    string `json:"welcome_code"`    //	如果满足发送欢迎语条件（条件为：用户在过去48小时里未收过欢迎语，且未向客服发过消息），会返回该字段。	可用该welcome_code调用发送事件响应消息接口给客户发送欢迎语。
		WechatChannels struct {
			Nickname     string `json:"nickname"`      //视频号名称，视频号场景值为1、2、3时返回此项
			ShopNickname string `json:"shop_nickname"` //视频号小店名称，视频号场景值为4、5时返回此项
			Scene        uint32 `json:"scene"`         //视频号场景值。1：视频号主页，2：视频号直播间商品列表页，3：视频号商品橱窗
		} `json:"wechat_channels"` //进入会话的视频号信息，从视频号进入会话才有值
	} `json:"event"`
}

// 消息发送失败事件msg_send_fail
type EventMsgSendFail struct {
	OpenKfid       string `json:"open_kfid"`       //客服账号ID
	ExternalUserid string `json:"external_userid"` //客户UserID
	FailMsgid      string `json:"fail_msgid"`      //发送失败的消息msgid
	FailType       uint32 `json:"fail_type"`       //失败类型。0-未知原因 1-客服账号已删除 2-应用已关闭 4-会话已过期，超过48小时 5-会话已关闭 6-超过5条限制 8-主体未验证 10-用户拒收 11-企业未有成员登录企业微信App（排查方法：企业至少一个成员通过手机号验证/微信授权登录企业微信App即可）
}

// 接待人员接待状态变更事件servicer_status_change
type EventServicerStatusChange struct {
	OpenKfid       string `json:"open_kfid"`       //客服账号ID
	ServicerUserid string `json:"servicer_userid"` //接待人员userid
	Status         uint32 `json:"status"`          //状态类型。1-接待中 2-停止接待
	StopType       uint32 `json:"stop_type"`       //接待人员的状态为「停止接待」的子类型。0:停止接待,1:暂时挂起
}

// 会话状态变更事件session_status_change
type KfMsgEventSessionStatusChange struct {
	KfMsgCommon
	Event struct {
		EventType         string `json:"event_type"`          //用户进入会话事件enter_session
		OpenKfid          string `json:"open_kfid"`           //客服账号ID
		ExternalUserid    string `json:"external_userid"`     //客户UserID
		ChangeType        uint32 `json:"change_type"`         //变更类型，均为接待人员在企业微信客户端操作触发。1-从接待池接入会话 2-转接会话 3-结束会话 4-重新接入已结束/已转接会话
		OldServicerUserid string `json:"old_servicer_userid"` //老的接待人员userid。仅change_type为2、3和4有值
		NewServicerUserid string `json:"new_servicer_userid"` //新的接待人员userid。仅change_type为1、2和4有值
		MsgCode           string `json:"msg_code"`            //用于发送事件响应消息的code，仅change_type为1和3时，会返回该字段。可用该msg_code调用发送事件响应消息接口给客户发送回复语或结束语。
	} `json:"event"`
}

var _ bodyer = ReqKfSyncMsg{}

func (x ReqKfSyncMsg) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKfSyncMsg{}

func (x ResKfSyncMsg) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKfSyncMsg(req ReqKfSyncMsg) (ResKfSyncMsg, error) {
	var resp ResKfSyncMsg
	err := c.executeWXApiPost("/cgi-bin/kf/sync_msg", req, &resp, true)
	if err != nil {
		return ResKfSyncMsg{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKfSyncMsg{}, bizErr
	}
	return resp, nil
}

type ResKfSyncMsgStr struct {
	CommonResp
	NextCursor string        `json:"next_cursor"` //下次调用带上该值，则从当前的位置继续往后拉，以实现增量拉取。	强烈建议对该字段入库保存，每次请求读取带上，请求结束后更新。避免因意外丢，导致必须从头开始拉取，引起消息延迟。
	HasMore    uint32        `json:"has_more"`    //是否还有更多数据。0-否；1-是。不能通过判断msg_list是否空来停止拉取，可能会出现has_more为1，而msg_list为空的情况
	MsgList    []interface{} `json:"msg_list"`
}

func (c *ApiClient) ExecKfSyncMsgStr(req ReqKfSyncMsg) (ResKfSyncMsgStr, error) {
	var resp ResKfSyncMsgStr
	//token, _ := c.GetToken()
	wxUrlWithToken := c.composeWXURLWithToken("/cgi-bin/kf/sync_msg", req, true)
	url := wxUrlWithToken.String()
	//url := fmt.Sprintf("https://qyapi.weixin.qq.com/cgi-bin/kf/sync_msg?access_token=%v", token)
	reqByte, _ := json.Marshal(req)
	dataByte, _ := utils.PostJson(url, string(reqByte))
	fmt.Println(string(dataByte))
	json.Unmarshal(dataByte, &resp)
	return resp, nil
}
