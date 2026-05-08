package thirdplatform

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"gitlab.richmall.com.cn/tool/infra/wechat/context"
	"gitlab.richmall.com.cn/tool/infra/wechat/util"
	"io/ioutil"
	"net/http"
	"net/url"
)

const (
	getTemplateDraftlistURL               = "https://api.weixin.qq.com/wxa/gettemplatedraftlist"
	addToTemplateURL                      = "https://api.weixin.qq.com/wxa/addtotemplate"
	getTemplateListURL                    = "https://api.weixin.qq.com/wxa/gettemplatelist"
	deleteTemplateURL                     = "https://api.weixin.qq.com/wxa/deletetemplate"
	modifyThirdpartyServerDomainURL       = "https://api.weixin.qq.com/cgi-bin/component/modify_wxa_server_domain"
	getThirdpartyJumpDomainConfirmFileURL = "https://api.weixin.qq.com/cgi-bin/component/get_domain_confirmfile"
	modifyThirdpartyJumpDomainURL         = "https://api.weixin.qq.com/cgi-bin/component/modify_wxa_jump_domain"
	thirdpartyCode2SessionUrl             = "https://api.weixin.qq.com/sns/component/jscode2session"
)

// ThirdPlatform struct
type ThirdPlatform struct {
	*context.Context
}

// NewThirdPlatform 实例
func NewThirdPlatform(context *context.Context) *ThirdPlatform {
	tPlatform := new(ThirdPlatform)
	tPlatform.Context = context
	return tPlatform
}

// -----------------------------------------------------------------------------------------------------------------
// GetTemplateDraftlist 获取草稿箱列表
// 返回
type ResTemplateDraftlist struct {
	util.CommonError
	DraftList []DraftList `json:"draft_list"`
}
type DraftList struct {
	CreateTime  int    `json:"create_time"`  //开发者上传草稿时间戳
	UserVersion string `json:"user_version"` //版本号，开发者自定义字段
	UserDesc    string `json:"user_desc"`    //版本描述 开发者自定义字段
	DraftId     int    `json:"draft_id"`     //草稿 id
}

// GetTemplateDraftlist
func (thirdPlatform *ThirdPlatform) GetTemplateDraftlist() (res ResTemplateDraftlist, err error) {
	var accessToken string
	accessToken, err = thirdPlatform.GetComponentAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getTemplateDraftlistURL, accessToken)
	var response []byte
	response, err = util.HTTPGet(uri)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetTemplateDraftlist Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// AddToTemplate 将草稿添加到模板库
// 请求
type ReqAddToTemplate struct {
	DraftId      int `json:"draft_id"`      //草稿 id
	TemplateType int `json:"template_type"` //默认值是0，对应普通模板；可选1，对应标准模板库
}

// 返回
type ResAddToTemplate struct {
	util.CommonError
}

// AddToTemplate
func (thirdPlatform *ThirdPlatform) AddToTemplate(draftId, templateType int) (res ResAddToTemplate, err error) {
	accessToken, err := thirdPlatform.GetComponentAccessToken()
	if err != nil {
		return
	}
	req := ReqAddToTemplate{
		DraftId:      draftId,
		TemplateType: templateType,
	}
	uri := fmt.Sprintf("%s?access_token=%s", addToTemplateURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	return
}

// -----------------------------------------------------------------------------------------------------------------
// GetTemplateList 获取模板列表
// 返回
type ResGetTemplateList struct {
	util.CommonError
	TemplateList []TemplateList `json:"template_list"`
}
type TemplateList struct {
	CreateTime             int            `json:"create_time"`              //开发者上传草稿时间戳
	UserVersion            string         `json:"user_version"`             //版本号，开发者自定义字段
	UserDesc               string         `json:"user_desc"`                //版本描述 开发者自定义字段
	TemplateId             int            `json:"template_id"`              //模板 id
	DraftId                int            `json:"draft_id"`                 //草稿 id
	SourceMiniprogramAppid string         `json:"source_miniprogram_appid"` //开发小程序的appid
	SourceMiniprogram      string         `json:"source_miniprogram"`       //开发小程序的名称
	TemplateType           int            `json:"template_type"`            //0对应普通模板，1对应标准模板
	CategoryList           []CategoryList `json:"category_list"`            //标准模板的类目信息；如果是普通模板则值为空的数组
	AuditScene             int            `json:"audit_scene"`              //标准模板的场景标签；普通模板不返回该值
	AuditStatus            int            `json:"audit_status"`             //标准模板的审核状态；普通模板不返回该值
	Reason                 string         `json:"reason"`                   //标准模板的审核驳回的原因，；普通模板不返回该值
}
type CategoryList struct {
	Address     string `json:"address"`      //小程序的页面，可通过"获取小程序的页面列表getCodePage"接口获得
	Tag         string `json:"tag"`          //小程序的标签，用空格分隔，标签至多 10 个，标签长度至多 20
	FirstClass  string `json:"first_class"`  //一级类目名称，可通过"getAllCategoryName"接口获取
	SecondClass string `json:"second_class"` //二级类目名称，可通过"getAllCategoryName"接口获取
	ThirdClass  string `json:"third_class"`  //三级类目名称，可通过"getAllCategoryName"接口获取
	Title       string `json:"title"`        //小程序页面的标题,标题长度至多 32
	FirstId     int    `json:"first_id"`     //一级类目id，可通过"getAllCategoryName"接口获取
	SecondId    int    `json:"second_id"`    //二级类目id，可通过"getAllCategoryName"接口获取
	ThirdId     int    `json:"third_id"`     //三级类目id，可通过"getAllCategoryName"接口获取
}

// GetTemplateList
func (thirdPlatform *ThirdPlatform) GetTemplateList(templateType int) (res ResGetTemplateList, err error) {
	var accessToken string
	accessToken, err = thirdPlatform.GetComponentAccessToken()
	if err != nil {
		return
	}
	uri, _ := url.Parse(getTemplateListURL)
	q := uri.Query()
	q.Set("access_token", accessToken)
	q.Set("template_type", utils.Strval(templateType))
	uri.RawQuery = q.Encode()
	response, err := util.HTTPGet(uri.String())
	if err != nil {
		return
	}
	//var tlist []TemplateList
	err = json.Unmarshal(response, &res)
	//json.Unmarshal(res.TemplateList, &tlist)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetTemplateList Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// DeleteTemplate 删除代码模板
// 请求
type ReqDeleteTemplate struct {
	TemplateId int `json:"template_id"` //模板 id
}

// 返回
type ResDeleteTemplate struct {
	util.CommonError
}

// DeleteTemplate
func (thirdPlatform *ThirdPlatform) DeleteTemplate(templateId int) (res ResDeleteTemplate, err error) {
	var req ReqDeleteTemplate
	accessToken, err := thirdPlatform.GetComponentAccessToken()
	if err != nil {
		return
	}
	req = ReqDeleteTemplate{
		TemplateId: templateId,
	}
	uri := fmt.Sprintf("%s?access_token=%s", deleteTemplateURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("DeleteTemplate Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// ReqModifyThirdpartyServerDomain 设置第三方平台服务器域名
// 请求
type ReqModifyThirdpartyServerDomain struct {
	Action                    string `json:"action"`                       //操作类型。可选值请看下文
	WxaServerDomain           string `json:"wxa_server_domain"`            //最多可以添加1000个服务器域名，以;隔开。注意：域名不需带有http:// 等协议内容，也不能在域名末尾附加详细的 URI 地址，严格按照类似 www.qq.com 的写法。
	IsModifyPublishedTogether bool   `json:"is_modify_published_together"` //是否同时修改“全网发布版本的值”。（false：只改“测试版”；true：同时改“测试版”和“全网发布版”）省略时，默认为false。
}

// 返回
type ResModifyThirdpartyServerDomain struct {
	util.CommonError
	PublishedWxaServerDomain string `json:"published_wxa_server_domain"` //目前生效的 “全网发布版”第三方平台“小程序服务器域名”。如果修改失败，该字段不会返回。如果没有已发布的第三方平台，该字段也不会返回。
	TestingWxaServerDomain   string `json:"testing_wxa_server_domain"`   //目前生效的 “测试版”第三方平台“小程序服务器域名”。如果修改失败，该字段不会返回
	InvalidWxaServerDomain   string `json:"invalid_wxa_server_domain"`   //未通过验证的域名。如果不存在未通过验证的域名，该字段不会返回。
}

// ModifyThirdpartyServerDomain
func (thirdPlatform *ThirdPlatform) ModifyThirdpartyServerDomain(req ReqModifyThirdpartyServerDomain) (res ResModifyThirdpartyServerDomain, err error) {
	accessToken, err := thirdPlatform.GetComponentAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", modifyThirdpartyServerDomainURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("ModifyThirdpartyServerDomain Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// GetThirdpartyJumpDomainConfirmFile 获取第三方平台业务域名校验文件
type ResGetThirdpartyJumpDomainConfirmFile struct {
	util.CommonError
	FileName    string `json:"file_name"`    //文件名
	FileContent string `json:"file_content"` //文件内容
}

// GetThirdpartyJumpDomainConfirmFile
func (thirdPlatform *ThirdPlatform) GetThirdpartyJumpDomainConfirmFile() (res ResGetThirdpartyJumpDomainConfirmFile, err error) {
	accessToken, err := thirdPlatform.GetComponentAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getThirdpartyJumpDomainConfirmFileURL, accessToken)
	//response, err := util.PostJSON(uri, req)
	//if err != nil {
	//	return
	//}
	response, err := http.Post(uri, "application/json;charset=utf-8", nil)
	re, _ := ioutil.ReadAll(response.Body)
	err = json.Unmarshal(re, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetThirdpartyJumpDomainConfirmFile Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// ModifyThirdpartyJumpDomain 设置第三方平台业务域名
// 请求
type ReqModifyThirdpartyJumpDomain struct {
	Action                    string `json:"action"`                       //操作类型。可选值请看下文
	WxaJumpH5Domain           string `json:"wxa_jump_h5_domain"`           //最多可以添加200个小程序业务域名，以;隔开。注意：域名不需带有http:// 等协议内容，也不能在域名末尾附加详细的 URI 地址，严格按照类似 www.qq.com 的写法。
	IsModifyPublishedTogether bool   `json:"is_modify_published_together"` //是否同时修改“全网发布版本的值”。（false：只改“测试版”；true：同时改“测试版”和“全网发布版”）省略时，默认为false。
}

// 返回
type ResModifyThirdpartyJumpDomain struct {
	util.CommonError
	PublishedWxaJumpH5Domain string `json:"published_wxa_jump_h5_domain"` //目前生效的 “全网发布版”第三方平台“小程序业务域名”。如果修改失败，该字段不会返回。如果没有已发布的第三方平台，该字段也不会返回。
	TestingWxaJumpH5Domain   string `json:"testing_wxa_jump_h5_domain"`   //目前生效的 “测试版”第三方平台“小程序业务域名”。如果修改失败，该字段不会返回
	InvalidWxaJumpH5Domain   string `json:"invalid_wxa_jump_h5_domain"`   //未通过验证的域名。如果不存在未通过验证的域名，该字段不会返回。
	ErrmsgStr                string `json:"errmsg_str"`
}

// ModifyThirdpartyJumpDomain
func (thirdPlatform *ThirdPlatform) ModifyThirdpartyJumpDomain(req ReqModifyThirdpartyJumpDomain) (res ResModifyThirdpartyJumpDomain, err error) {
	accessToken, err := thirdPlatform.GetComponentAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", modifyThirdpartyJumpDomainURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("ModifyThirdpartyJumpDomain Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

type ReqThirdpartyCode2Session struct {
	Appid          string `json:"appid"`
	GrantType      string `json:"grant_type"`
	ComponentAppid string `json:"component_appid"`
	JsCode         string `json:"js_code"`
}
type ResThirdpartyCode2Session struct {
	util.CommonError
	SessionKey string `json:"session_key"`
	Openid     string `json:"openid"`
	Unionid    string `json:"unionid"`
}

func (thirdPlatform *ThirdPlatform) ThirdpartyCode2Session(req ReqThirdpartyCode2Session) (res ResThirdpartyCode2Session, err error) {
	accessToken, err := thirdPlatform.GetComponentAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?component_access_token=%s&appid=%s&grant_type=%s&component_appid=%s&js_code=%s", thirdpartyCode2SessionUrl, accessToken, req.Appid, req.GrantType, req.ComponentAppid, req.JsCode)
	response, err := util.HTTPGet(uri)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("ThirdpartyCode2Session Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}
