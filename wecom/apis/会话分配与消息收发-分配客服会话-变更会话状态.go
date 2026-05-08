package apis

import (
	"encoding/json"
)

/*
0	未处理			新会话接入（客户发消息咨询）。可选择：1.直接用API自动回复消息。2.放进待接入池等待接待人员接待。3.指定接待人员（接待人员须处于“正在接待”中，下同）进行接待
1	由智能助手接待	可使用API回复消息。可选择转入待接入池或者指定接待人员处理。
2	待接入池排队中	在待接入池中排队等待接待人员接入。可选择转为指定人员接待
3	由人工接待		人工接待中。可选择转接给其他接待人员处理或者结束会话。
4	已结束/未开始	会话已经结束或未开始（客户进入会话，还没上行消息）。不允许通过API变更会话状态，客户发消息咨询后会话状态变为“未处理”。接待人员通过客户端在已结束会话中成功发送消息后，会话状态变为“由人工接待”，此时会产生会话状态变更回调事件（4-重新接入已结束/已转接会话）。
*/
type ReqKfServiceStateTrans struct {
	OpenKfid       string `json:"open_kfid"`       //客服账号ID
	ExternalUserid string `json:"external_userid"` //微信客户的external_userid
	ServiceState   int    `json:"service_state"`   //当前的会话状态，状态定义参考概述中的表格
	ServicerUserid string `json:"servicer_userid"` //接待人员的userid。第三方应用为密文userid，即open_userid。仅当state=3时有效
}

type ResKfServiceStateTrans struct {
	CommonResp
	MsgCode string `json:"msg_code"` //用于发送响应事件消息的code，将会话初次变更为service_state为2和3时，返回回复语code，service_state为4时，返回结束语code。	可用该code调用发送事件响应消息接口给客户发送事件响应消息
}

var _ bodyer = ReqKfServiceStateTrans{}

func (x ReqKfServiceStateTrans) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

var _ bodyer = ResKfServiceStateTrans{}

func (x ResKfServiceStateTrans) intoBody() ([]byte, error) {
	result, err := json.Marshal(x)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *ApiClient) ExecKfServiceStateTrans(req ReqKfServiceStateTrans) (ResKfServiceStateTrans, error) {
	var resp ResKfServiceStateTrans
	err := c.executeWXApiPost("/cgi-bin/kf/service_state/trans", req, &resp, true)
	if err != nil {
		return ResKfServiceStateTrans{}, err
	}
	if bizErr := resp.TryIntoErr(); bizErr != nil {
		return ResKfServiceStateTrans{}, bizErr
	}
	return resp, nil
}
