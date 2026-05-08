package mprogram

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/wechat/util"
)

/**
 * 小程序隐私条款
 */

const (
	SetPrivacySettingURL = "https://api.weixin.qq.com/cgi-bin/component/setprivacysetting"
	GetPrivacySettingURL = "https://api.weixin.qq.com/cgi-bin/component/getprivacysetting"
)

type PrivacyInfo struct {
	OwnerSetting PrivacyOwnerSetting `json:"owner_setting"`
	SettingList  []PrivacySetting    `json:"setting_list"`
	PrivacyVer   int                 `json:"privacy_ver"`
}
type PrivacyOwnerSetting struct {
	ContactEmail         string `json:"contact_email"`
	ContactPhone         string `json:"contact_phone"`
	ContactQq            string `json:"contact_qq"`
	ContactWeixin        string `json:"contact_weixin"`
	ExtFileMediaId       string `json:"ext_file_media_id"`
	NoticeMethod         string `json:"notice_method"`
	StoreExpireTimestamp string `json:"store_expire_timestamp"`
}
type PrivacySetting struct {
	PrivacyKey  string `json:"privacy_key"`  //官方的可选值参考下方说明；该字段也支持自定义。同适用于sdk收集的信息描述。
	PrivacyText string `json:"privacy_text"` //请填写收集该信息的用途。例如privacy_key=Location（位置信息），那么privacy_text则填写收集位置信息的用途。无需再带上“为了”或者“用于”这些字眼，小程序端的显示格式是为了xxx，因此开发者只需要直接填写用途即可。同适用于sdk收集的信息用途描述。
}

// 返回
type ResSetPrivacySetting struct {
	util.CommonError
}

type ReqGetPrivacySetting struct {
	PrivacyVer int `json:"privacy_ver"` //1表示现网版本，即，传1则该接口返回的内容是现网版本的；2表示开发版，即，传2则该接口返回的内容是开发版本的。默认是2。
}

type ResPrivacySetting struct {
	util.CommonError
	CodeExist          int                 `json:"code_exist"`            //代码是否存在， 0 不存在， 1 存在 。如果最近没有通过commit接口上传代码，则会出现 code_exist=0的情况。
	PrivacyList        []string            `json:"privacy_list"`          //代码检测出来的用户信息类型（privacy_key）
	SettingList        []PrivacySetting    `json:"setting_list"`          //要收集的用户信息配置
	UpdateTime         int                 `json:"update_time"`           //更新时间
	OwnerSetting       PrivacyOwnerSetting `json:"owner_setting"`         //收集方（开发者）信息配置
	PrivacyDesc        PrivacyDescList     `json:"privacy_desc"`          //用户信息类型对应的中英文描述
	SdkPrivacyInfoList []SdkPrivacyInfo    `json:"sdk_privacy_info_list"` //sdk收集的用户信息配置
}

type SdkPrivacyInfo struct {
	SdkName    string           `json:"sdk_name"`     //sdk的名称
	SdkBizName string           `json:"sdk_biz_name"` //sdk提供方的主体名称
	SdkList    []PrivacySetting `json:"sdk_list"`     //sdk收集的用户信息配置
}

type PrivacyDescList struct {
	PrivacyKey  string `json:"privacy_key"`
	PrivacyDesc string `json:"privacy_desc"`
}

func (mProgram *MProgram) SetPrivacySetting(req *PrivacyInfo) (res ResSetPrivacySetting, err error) {
	//帮助文档 https://developers.weixin.qq.com/doc/oplatform/Third-party_Platforms/2.0/api/privacy_config/set_privacy_setting.html
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}

	uri := fmt.Sprintf("%s?access_token=%s", SetPrivacySettingURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("SetPrivacySetting Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

func (mProgram *MProgram) GetPrivacySetting(req *ReqGetPrivacySetting) (res ResPrivacySetting, err error) {
	//帮助文档 https://developers.weixin.qq.com/doc/oplatform/openApi/OpenApiDoc/miniprogram-management/privacy-management/getPrivacySetting.html
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}

	url := fmt.Sprintf("%s?access_token=%s", GetPrivacySettingURL, accessToken)
	response, err := util.PostJSON(url, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("SetPrivacySetting Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}
