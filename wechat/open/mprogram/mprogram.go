package mprogram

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
	commitMProgramURL             = "https://api.weixin.qq.com/wxa/commit"
	getCodePageURL                = "https://api.weixin.qq.com/wxa/get_page"
	getTrialQRCodeURL             = "https://api.weixin.qq.com/wxa/get_qrcode"
	getFormalQRCodeURL            = "https://api.weixin.qq.com/wxa/getwxacodeunlimit"
	submitAuditURL                = "https://api.weixin.qq.com/wxa/submit_audit"
	getAuditStatusURL             = "https://api.weixin.qq.com/wxa/get_auditstatus"
	undoAuditURL                  = "https://api.weixin.qq.com/wxa/undocodeaudit"
	releaseMProgramURL            = "https://api.weixin.qq.com/wxa/release"
	revertCodeReleaseURL          = "https://api.weixin.qq.com/wxa/revertcoderelease"
	grayReleaseURL                = "https://api.weixin.qq.com/wxa/grayrelease"
	getGrayReleasePlanURL         = "https://api.weixin.qq.com/wxa/getgrayreleaseplan"
	setVisitStatusURL             = "https://api.weixin.qq.com/wxa/change_visitstatus"
	revertGrayReleaseURL          = "https://api.weixin.qq.com/wxa/revertgrayrelease"
	getvisitstatusURL             = "https://api.weixin.qq.com/wxa/getvisitstatus"
	getSupportVersionURL          = "https://api.weixin.qq.com/cgi-bin/wxopen/getweappsupportversion"
	modifyServerDomainURL         = "https://api.weixin.qq.com/wxa/modify_domain"
	modifyJumpDomainURL           = "https://api.weixin.qq.com/wxa/setwebviewdomain"
	getJumpDomainConfirmFile      = "https://api.weixin.qq.com/wxa/get_webviewdomain_confirmfile"
	modifyServerDomainDirectlyURL = "https://api.weixin.qq.com/wxa/modify_domain_directly"
	modifyJumpDomainDirectlyURL   = "https://api.weixin.qq.com/wxa/setwebviewdomain_directly"
	getLatestAuditStatusURL       = "https://api.weixin.qq.com/wxa/get_latest_auditstatus"
	getVersionInfoURL             = "https://api.weixin.qq.com/wxa/getversioninfo"
	getJumpQRCodeURL              = "https://api.weixin.qq.com/cgi-bin/wxopen/qrcodejumpget"
	AddJumpQRCodeURL              = "https://api.weixin.qq.com/cgi-bin/wxopen/qrcodejumpadd"
	PublishJumpQRCodeURL          = "https://api.weixin.qq.com/cgi-bin/wxopen/qrcodejumppublish"
	DeleteJumpQRCodeURL           = "https://api.weixin.qq.com/cgi-bin/wxopen/qrcodejumpdelete"
	DownloadQRCodeTextURL         = "https://api.weixin.qq.com/cgi-bin/wxopen/qrcodejumpdownload"
	getEffectiveServerDomainURL   = "https://api.weixin.qq.com/wxa/get_effective_domain"
	getEffectiveJumpDomainURL     = "https://api.weixin.qq.com/wxa/get_effective_webviewdomain"
	BindTesterURL                 = "https://api.weixin.qq.com/wxa/bind_tester"
	UnbindTesterURL               = "https://api.weixin.qq.com/wxa/unbind_tester"
	GetTesterURL                  = "https://api.weixin.qq.com/wxa/memberauth"
	setCodeAuditQuotaURL          = "https://api.weixin.qq.com/wxa/queryquota"
	applyPrivacyInterfaceURL      = "https://api.weixin.qq.com/wxa/security/apply_privacy_interface"
	getPrivacyInterfaceURL        = "https://api.weixin.qq.com/wxa/security/get_privacy_interface"
	getGenerateUrlLink            = "https://api.weixin.qq.com/wxa/generate_urllink"
)

// MProgram struct
type MProgram struct {
	*context.Context
}

// NewThirdPlatform 实例
func NewMProgram(context *context.Context) *MProgram {
	mProgram := new(MProgram)
	mProgram.Context = context
	return mProgram
}

// -----------------------------------------------------------------------------------------------------------------
// CommitMProgram 上传代码并生成体验版
// 请求
type ReqCommitMProgram struct {
	TemplateId  int    `json:"template_id"`  //代码库中的代码模板 ID，可通过getTemplateList接口获取代码模板template_id。注意，如果该模板id为标准模板库的模板id，则ext_json可支持的参数为：{"extAppid":" ", "ext": {}, "window": {}}
	ExtJson     string `json:"ext_json"`     //为了方便第三方平台的开发者引入 extAppid 的开发调试工作，引入ext.json配置文件概念，该参数则是用于控制ext.json配置文件的内容。关于该参数的补充说明请查看下方的"ext_json补充说明"
	UserVersion string `json:"user_version"` //代码版本号，开发者可自定义（长度不要超过 64 个字符）
	UserDesc    string `json:"user_desc"`    //代码描述，开发者可自定义
}

// 返回
type ResCommitMProgram struct {
	util.CommonError
}

// GetTemplateDraftlist
func (mProgram *MProgram) CommitMProgram(req ReqCommitMProgram) (res ResCommitMProgram, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}

	uri := fmt.Sprintf("%s?access_token=%s", commitMProgramURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("CommitMProgram Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getCodePage 获取已上传的代码页面列表
// 返回
type ResGetCodePage struct {
	util.CommonError
	PageList []string `json:"page_list"` //page_list 页面配置列表
}

func (mProgram *MProgram) GetCodePage() (res ResGetCodePage, err error) {
	var accessToken string
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getCodePageURL, accessToken)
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
		err = fmt.Errorf("GetCodePage Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getTrialQRCode 获取体验版二维码
// 请求
type ReqGetTrialQRCode struct {
	Path string `json:"path"` //指定二维码扫码后直接进入指定页面并可同时带上参数
}

// 返回
type ResGetTrialQRCode struct {
	util.CommonError
}

// GetTrialQRCode
func (mProgram *MProgram) GetTrialQRCode(req ReqGetTrialQRCode) (res []byte, err error) {
	var accessToken string
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri, _ := url.Parse(getTrialQRCodeURL)
	path := url.QueryEscape(req.Path) //urlEncode编码
	q := uri.Query()
	q.Set("access_token", accessToken)
	q.Set("path", utils.Strval(path))
	uri.RawQuery = q.Encode()
	response, err := util.HTTPGet(uri.String())
	if err != nil {
		return
	}
	//err = json.Unmarshal(response, &res)
	//if err != nil {
	//	return
	//}
	//if res.ErrCode != 0 {
	//	err = fmt.Errorf("GetTrialQRCode Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
	//	return
	//}
	res = []byte(response)
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getFormalQRCode 获取正式版二维码
// 请求
type ReqGetFormalQRCode struct {
	Scene      string `json:"scene"`       //场景
	Page       string `json:"page"`        //默认是主页，页面 page，例如 pages/index/index，根路径前不要填加 /   非必填
	EnvVersion string `json:"env_version"` //要打开的小程序版本。正式版为 "release"，体验版为 "trial"，开发版为 "develop"。默认是正式版。
}

func (mProgram *MProgram) GetFormalQRCode(req ReqGetFormalQRCode) (res []byte, err error) {
	var (
		accessToken string
	)
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	marshalData, _ := json.Marshal(req)
	url := fmt.Sprintf("%v?access_token=%v", getFormalQRCodeURL, accessToken)
	dataByte, err := utils.PostJson(url, string(marshalData))
	return dataByte, err
}

// -----------------------------------------------------------------------------------------------------------------
// submitAudit 提交代码审核
// 请求
type ReqSubmitAudit struct {
	ItemList         []ItemList  `json:"item_list"`           //审核项列表（选填，至多填写 5 项）；类目是必填的，且要填写已经在小程序配置好的类目。
	FeedbackInfo     string      `json:"feedback_info"`       //反馈内容，至多 200 字
	FeedbackStuff    string      `json:"feedback_stuff"`      //用 | 分割的 media_id 列表，至多 5 张图片, 可以通过新增临时素材接口上传而得到
	VersionDesc      string      `json:"version_desc"`        //小程序版本说明和功能解释
	PreviewInfo      PreviewInfo `json:"preview_info"`        //预览信息（小程序页面截图和操作录屏）
	UgcDeclare       UgcDeclare  `json:"ugc_declare"`         //用户生成内容场景（UGC）信息安全声明
	PrivacyApiNotUse bool        `json:"privacy_api_not_use"` //用于声明是否不使用“代码中检测出但是未配置的隐私相关接口”
	OrderPath        string      `json:"order_path"`          //订单中心path
}
type ItemList struct {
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
type PreviewInfo struct {
	VideoIdList []string `json:"video_id_list"` //录屏mediaid列表，可以通过提审素材上传接口获得
	PicIdList   []string `json:"pic_id_list"`   //截屏mediaid列表，可以通过提审素材上传接口获得
}
type UgcDeclare struct {
	Scene          []int  `json:"scene"`            //UGC场景 0,不涉及用户生成内容, 1.用户资料,2.图片,3.视频,4.文本,5音频, 可多选,当scene填0时无需填写下列字段
	Method         []int  `json:"method"`           //内容安全机制 1.使用平台建议的内容安全API,2.使用其他的内容审核产品,3.通过人工审核把关,4.未做内容审核把关
	OtherSceneDesc string `json:"other_scene_desc"` //当scene选其他时的说明,不超时256字
	HasAuditTeam   int    `json:"has_audit_team"`   //是否有审核团队, 0.无,1.有,默认0
	AuditDesc      string `json:"audit_desc"`       //说明当前对UGC内容的审核机制,不超过256字
}
type ResSubmitAudit struct {
	util.CommonError
	Auditid int `json:"auditid"` //审核编号
}

// SubmitAudit
func (mProgram *MProgram) SubmitAudit(req ReqSubmitAudit) (res ResSubmitAudit, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", submitAuditURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("SubmitAudit Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getAuditStatus 查询审核单状态
// 请求
type ReqGetAuditStatus struct {
	Auditid int `json:"auditid"` //提交审核时获得的审核 id
}

// 返回
type ResGetAuditStatus struct {
	util.CommonError
	Status     int    `json:"status"`     //审核状态
	Reason     string `json:"reason"`     //当 status = 1 时，返回的拒绝原因; status = 4 时，返回的延后原因
	Screenshot string `json:"screenshot"` //当 status = 1 时，会返回审核失败的小程序截图示例
}

func (mProgram *MProgram) GetAuditStatus(req ReqGetAuditStatus) (res ResGetAuditStatus, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getAuditStatusURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetAuditStatus Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// undoAudit 撤回代码审核
// 返回
type ResUndoAuditURL struct {
	util.CommonError
}

func (mProgram *MProgram) UndoAudit() (res ResUndoAuditURL, err error) {
	var accessToken string
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", undoAuditURL, accessToken)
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
		err = fmt.Errorf("UndoAudit Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// releaseMProgram 发布已通过审核的小程序
// 返回
type ResReleaseMProgram struct {
	util.CommonError
}

func (mProgram *MProgram) ReleaseMProgram() (res ResReleaseMProgram, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", releaseMProgramURL, accessToken)
	response, err := util.PostJSON(uri, make(map[string]interface{}))
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("ReleaseMProgram Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// revertCodeRelease 小程序版本回退
// 请求
type ReqRevertCodeRelease struct {
	Action     string `json:"action"`      //只能填get_history_version。表示获取可回退的小程序版本。该参数为 URL 参数，非 Body 参数。
	AppVersion string `json:"app_version"` //默认是回滚到上一个版本；也可回滚到指定的小程序版本，可通过get_history_version获取app_version。该参数为 URL 参数，非 Body 参数
}

// 返回
type ResRevertCodeRelease struct {
	util.CommonError
	VersionList VersionList
}
type VersionList struct {
	AppVersion  int    `json:"app_version"`  //默认是回滚到
	UserVersion string `json:"user_version"` //模板版本号，开发者自定义字段
	UserDesc    string `json:"user_desc"`    //模板描述，开发者自定义字段
	CommitTime  int    `json:"commit_time"`  //更新时间，时间戳
}

func (mProgram *MProgram) RevertCodeRelease(req ReqRevertCodeRelease) (res ResRevertCodeRelease, err error) {
	var accessToken string
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri, _ := url.Parse(revertCodeReleaseURL)
	q := uri.Query()
	q.Set("access_token", accessToken)
	q.Set("action", utils.Strval(req.Action))
	q.Set("app_version", utils.Strval(req.AppVersion))
	uri.RawQuery = q.Encode()
	response, err := util.HTTPGet(uri.String())
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("RevertCodeRelease Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// grayRelease 分阶段发布
// 请求
type ReqGrayRelease struct {
	GrayPercentage          int  `json:"gray_percentage"`           //灰度的百分比 0~ 100 的整。如果gray_percentage=0，support_experiencer_first与support_debuger_first二选一必填
	SupportDebugerFirst     bool `json:"support_debuger_first"`     //true表示支持按体验成员灰度，默认是false
	SupportExperiencerFirst bool `json:"support_experiencer_first"` //true表示支持按项目成员灰度，默认是false
}

// 返回
type ResGrayRelease struct {
	util.CommonError
}

func (mProgram *MProgram) GrayRelease(req ReqGrayRelease) (res ResGrayRelease, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", grayReleaseURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GrayRelease Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getGrayReleasePlan 获取分阶段发布详情
// 返回
type ResGetGrayReleasePlan struct {
	util.CommonError
	GrayReleasePlan GrayReleasePlan `json:"gray_release_plan"` //分阶段发布计划详情
}
type GrayReleasePlan struct {
	Status                  int  `json:"status"`                    //0:初始状态 1:执行中 2:暂停中 3:执行完毕 4:被删除
	CreateTimestamp         int  `json:"create_timestamp"`          //分阶段发布计划的创建时间
	GrayPercentage          int  `json:"gray_percentage"`           //当前的灰度比例
	SupportDebugerFirst     bool `json:"support_debuger_first"`     //true表示支持按项目成员灰度
	SupportExperiencerFirst bool `json:"support_experiencer_first"` //true表示支持按体验成员灰度
}

func (mProgram *MProgram) GetGrayReleasePlan() (res ResGetGrayReleasePlan, err error) {
	var accessToken string
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getGrayReleasePlanURL, accessToken)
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
		err = fmt.Errorf("GetGrayReleasePlan Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// setVisitStatus 设置小程序服务状态
// 请求
type ReqSetVisitStatus struct {
	Action string `json:"action"` //设置可访问状态，发布后默认可访问，close 为不可见，open 为可见
}

// 返回
type ResSetVisitStatus struct {
	util.CommonError
}

func (mProgram *MProgram) SetVisitStatus(action string) (res ResSetVisitStatus, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	req := ReqSetVisitStatus{
		Action: action,
	}
	uri := fmt.Sprintf("%s?access_token=%s", setVisitStatusURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	return
}

// -----------------------------------------------------------------------------------------------------------------
// revertGrayRelease 取消分阶段发布
// 返回
type ResRevertGrayRelease struct {
	util.CommonError
}

func (mProgram *MProgram) RevertGrayRelease() (res ResRevertGrayRelease, err error) {
	var accessToken string
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", revertGrayReleaseURL, accessToken)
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
		err = fmt.Errorf("RevertGrayRelease Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getVisitStatus 查询小程序服务状态
// 返回
type ResGetVisitStatus struct {
	util.CommonError
	Status int `json:"status"` //服务状态。0表示已暂停服务（包含主动暂停服务违规被暂停服务）。1表示未暂停服务
}

func (mProgram *MProgram) GetVisitStatus() (res ResGetVisitStatus, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getvisitstatusURL, accessToken)
	response, err := http.Post(uri, "application/json;charset=utf-8", nil)
	re, _ := ioutil.ReadAll(response.Body)
	err = json.Unmarshal(re, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetVisitStatus Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getSupportVersion 查询各版本用户占比
// 返回
type ResGetSupportVersion struct {
	util.CommonError
	NowVersion string `json:"now_version"` //	当前版本
	UvInfo     UvInfo `json:"uv_info"`     //		版本的用户占比列表
}
type UvInfo struct {
	Items []Items `json:"items"` //	版本的用户占比列表
}
type Items struct {
	Version    string `json:"version"`    //	基础库版本号
	Percentage int    `json:"percentage"` //	该版本用户占比
}

func (mProgram *MProgram) GetSupportVersion() (res ResGetSupportVersion, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getSupportVersionURL, accessToken)
	response, err := http.Post(uri, "application/json;charset=utf-8", nil)
	re, _ := ioutil.ReadAll(response.Body)
	err = json.Unmarshal(re, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetSupportVersion Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// modifyServerDomain 配置小程序服务器域名
// 请求
type ReqModifyServerDomain struct {
	Action          string   `json:"action"`          //操作类型
	Requestdomain   []string `json:"requestdomain"`   //request 合法域名；当 action 是 get 时不需要此字段
	Wsrequestdomain []string `json:"wsrequestdomain"` //socket 合法域名；当 action 是 get 时不需要此字段
	Uploaddomain    []string `json:"uploaddomain"`    //uploadFile 合法域名；当 action 是 get 时不需要此字段
	Downloaddomain  []string `json:"downloaddomain"`  //downloadFile 合法域名；当 action 是 get 时不需要此字段
	Udpdomain       []string `json:"udpdomain"`       //udp 合法域名；当 action 是 get 时不需要此字段
	Tcpdomain       []string `json:"tcpdomain"`       //tcp 合法域名；当 action 是 get 时不需要此字段
}

// 返回
type ResModifyServerDomain struct {
	util.CommonError
	Requestdomain          []string `json:"requestdomain"`            //request 合法域名
	Wsrequestdomain        []string `json:"wsrequestdomain"`          //socket 合法域名
	Uploaddomain           []string `json:"uploaddomain"`             //uploadFile 合法域名
	Downloaddomain         []string `json:"downloaddomain"`           //downloadFile 合法域名
	Udpdomain              []string `json:"udpdomain"`                //udp 合法域名
	Tcpdomain              []string `json:"tcpdomain"`                //tcp 合法域名
	InvalidRequestdomain   []string `json:"invalid_requestdomain"`    //request 不合法域名
	InvalidWsrequestdomain []string `json:"invalid_wsrequestdomain	"` //	socket 不合法域名
	InvalidUploaddomain    []string `json:"invalid_uploaddomain"`     //uploadFile 不合法域名
	InvalidDownloaddomain  []string `json:"invalid_downloaddomain"`   //downloadFile 不合法域名
	InvalidUdpdomain       []string `json:"invalid_udpdomain"`        //	udp 不合法域名
	InvalidTcpdomain       []string `json:"invalid_tcpdomain"`        //	tcp 不合法域名
	NoIcpDomain            []string `json:"no_icp_domain"`            //没有经过icp备案的域名
}

// ModifyServerDomain
func (mProgram *MProgram) ModifyServerDomain(req ReqModifyServerDomain) (res ResModifyServerDomain, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", modifyServerDomainURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("ModifyServerDomain Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// 获取业务域名校验文件
// 返回
type ResGetJumpDomainConfirmFile struct {
	util.CommonError
	FileName    string `json:"file_name"`    //文件名
	FileContent string `json:"file_content"` //文件内容
}

func (mProgram *MProgram) GetJumpDomainConfirmFile() (res ResGetJumpDomainConfirmFile, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	type ReqGetJumpDomainConfirmFile struct {
	}
	uri := fmt.Sprintf("%s?access_token=%s", getJumpDomainConfirmFile, accessToken)
	response, err := util.PostJSON(uri, ReqGetJumpDomainConfirmFile{})
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("getJumpDomainConfirmFile Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// modifyServerDomainDirectly 快速配置小程序服务器域名
// 请求
type ReqModifyServerDomainDirectly struct {
	Action          string   `json:"action"`          //操作类型
	Requestdomain   []string `json:"requestdomain"`   //request 合法域名；当 action 是 get 时不需要此字段
	Wsrequestdomain []string `json:"wsrequestdomain"` //socket 合法域名；当 action 是 get 时不需要此字段
	Uploaddomain    []string `json:"uploaddomain"`    //uploadFile 合法域名；当 action 是 get 时不需要此字段
	Downloaddomain  []string `json:"downloaddomain"`  //downloadFile 合法域名；当 action 是 get 时不需要此字段
	Udpdomain       []string `json:"udpdomain"`       //udp 合法域名；当 action 是 get 时不需要此字段
	Tcpdomain       []string `json:"tcpdomain"`       //tcp 合法域名；当 action 是 get 时不需要此字段
}

// 返回
type ResModifyServerDomainDirectly struct {
	util.CommonError
	Requestdomain          []string `json:"requestdomain"`            //request 合法域名
	Wsrequestdomain        []string `json:"wsrequestdomain"`          //socket 合法域名
	Uploaddomain           []string `json:"uploaddomain"`             //uploadFile 合法域名
	Downloaddomain         []string `json:"downloaddomain"`           //downloadFile 合法域名
	Udpdomain              []string `json:"udpdomain"`                //udp 合法域名
	Tcpdomain              []string `json:"tcpdomain"`                //tcp 合法域名
	InvalidRequestdomain   []string `json:"invalid_requestdomain"`    //request 不合法域名
	InvalidWsrequestdomain []string `json:"invalid_wsrequestdomain	"` //	socket 不合法域名
	InvalidUploaddomain    []string `json:"invalid_uploaddomain"`     //uploadFile 不合法域名
	InvalidDownloaddomain  []string `json:"invalid_downloaddomain"`   //downloadFile 不合法域名
	InvalidUdpdomain       []string `json:"invalid_udpdomain"`        //	udp 不合法域名
	InvalidTcpdomain       []string `json:"invalid_tcpdomain"`        //	tcp 不合法域名
	NoIcpDomain            []string `json:"no_icp_domain"`            //没有经过icp备案的域名
}

// ModifyServerDomainDirectly
func (mProgram *MProgram) ModifyServerDomainDirectly(req ReqModifyServerDomainDirectly) (res ResModifyServerDomainDirectly, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", modifyServerDomainDirectlyURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("ModifyServerDomainDirectly Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// modifyJumpDomain 配置小程序业务域名
// 请求
type ReqModifyJumpDomain struct {
	Action        string   `json:"action"`        //操作类型，如果没有指定 action，则默认将第三方平台登记的小程序业务域名全部添加到该小程序
	Webviewdomain []string `json:"webviewdomain"` //小程序业务域名，当 action 参数是 get 时不需要此字段
}

// 返回
type ResModifyJumpDomain struct {
	util.CommonError
}

// ModifyJumpDomain
func (mProgram *MProgram) ModifyJumpDomain(req ReqModifyJumpDomain) (res ResModifyJumpDomain, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", modifyJumpDomainURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	return
}

// -----------------------------------------------------------------------------------------------------------------
// modifyJumpDomainDirectly 快速配置小程序业务域名
// 请求
type ReqModifyJumpDomainDirectly struct {
	Action        string   `json:"action"`        //操作类型，如果没有指定 action，则默认将第三方平台登记的小程序业务域名全部添加到该小程序
	Webviewdomain []string `json:"webviewdomain"` //小程序业务域名，当 action 参数是 get 时不需要此字段
}

// 返回
type ResModifyJumpDomainDirectly struct {
	util.CommonError
}

// ModifyJumpDomainDirectly
func (mProgram *MProgram) ModifyJumpDomainDirectly(req ReqModifyJumpDomainDirectly) (res ResModifyJumpDomainDirectly, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", modifyJumpDomainDirectlyURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	return
}

// -----------------------------------------------------------------------------------------------------------------
// GetLatestAuditStatus 查询最新一次审核单状态
// 返回
type ResGetLatestAuditStatus struct {
	util.CommonError
	Auditid            int    `json:"auditid"`               //最新的审核id
	Status             int    `json:"status"`                //审核状态
	StatusValue        string `json:"status_value"`          //审核状态
	Reason             string `json:"reason"`                //当审核被拒绝时，返回的拒绝原因
	Screenshot         string `json:"screenshot"`            //当审核被拒绝时，会返回审核失败的小程序截图示例。用 竖线I 分隔的 media_id 的列表，可通过获取永久素材接口拉取截图内容
	UserVersion        string `json:"user_version"`          //审核版本
	UserDesc           string `json:"user_desc"`             //版本描述
	SubmitAuditTime    int64  `json:"submit_audit_time"`     //时间戳，提交审核的时间
	SubmitAuditTimeStr string `json:"submit_audit_time_str"` //时间戳，提交审核的时间
}

// GetLatestAuditStatus
func (mProgram *MProgram) GetLatestAuditStatus() (res ResGetLatestAuditStatus, err error) {
	var accessToken string
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getLatestAuditStatusURL, accessToken)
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
		err = fmt.Errorf("GetLatestAuditStatus Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getVersionInfo 查询小程序版本信息
type ResGetVersionInfo struct {
	util.CommonError
	ExpInfo     ExpInfo     `json:"exp_info"`     //体验版信息
	ReleaseInfo ReleaseInfo `json:"release_info"` //线上版信息
}
type ExpInfo struct {
	ExpTime    int64  `json:"exp_time"` //提交体验版的时间
	ExpTimeStr string `json:"exp_time_str"`
	ExpVersion string `json:"exp_version"` //体验版版本信息
	ExpDesc    string `json:"exp_desc"`    //体验版版本描述
}
type ReleaseInfo struct {
	ReleaseTime    int64  `json:"release_time"` //发布线上版的时间
	ReleaseTimeStr string `json:"release_time_str"`
	ReleaseVersion string `json:"release_version"` //线上版版本信息
	ReleaseDesc    string `json:"release_desc"`    //线上版本描述
}

// GetVersionInfo
func (mProgram *MProgram) GetVersionInfo() (res ResGetVersionInfo, err error) {
	var accessToken string
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getVersionInfoURL, accessToken)
	response, err := util.PostJSON(uri, ReqGetAccountBasicInfo{})
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetVersionInfo Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getJumpQRCode 获取已设置的二维码规则
// 请求
type ReqgetJumpQRCode struct {
	Appid      string   `json:"appid"`                        //小程序的appid。获取“扫服务号二维码打开小程序”已设置的二维码规则才需要传这个参数。
	GetType    int      `json:"get_type"`                     //默认值为0。 0：查询最近新增 10000 条（数量大建议用1或者2）；1：prefix查询；2：分页查询，按新增顺序返回。获取“扫服务号二维码打开小程序”已设置的二维码规则才需要传这个参数
	PrefixList []string `json:"is_modify_published_together"` //prefix查询，get_type=1 必传，最多传 200 个前缀。获取“扫服务号二维码打开小程序”已设置的二维码规则才需要传这个参数。
	PageNum    int      `json:"page_num"`                     //页码，get_type=2 必传，从 1 开始。获取“扫服务号二维码打开小程序”已设置的二维码规则才需要传这个参数。
	PageSize   int      `json:"page_size"`                    //每页数量，get_type=2 必传，最大为 200。获取“扫服务号二维码打开小程序”已设置的二维码规则才需要传这个参数
}

// 返回
type ResgetJumpQRCode struct {
	util.CommonError
	RuleList           []RuleList `json:"rule_list"`            //	二维码规则详情列表
	QrcodejumpOpen     int        `json:"qrcodejump_open"`      //	是否已经打开二维码跳转链接设置
	ListSize           int        `json:"list_size"`            //	二维码规则数量
	QrcodejumpPubQuota int        `json:"qrcodejump_pub_quota"` //	本月还可发布的次数
	TotalCount         int        `json:"total_count"`          //	二维码规则总数据量，用于分页查询
}
type RuleList struct {
	Prefix      string   `json:"prefix"`       //二维码规则，说明，服务号二维码规则已过滤不展示。
	Path        string   `json:"prefix"`       //小程序功能页面
	State       int      `json:"state"`        //发布标志位，1 表示未发布，2 表示已发布
	OpenVersion int      `json:"open_version"` //二维码规则
	DebugUrl    []string `json:"debug_url"`    //测试链接（选填）可填写不多于 5 个用于测试的二维码完整链接，此链接必须符合已填写的二维码规则。获取“扫普通二维码打开小程序”已设置的二维码规则才返回这个参数
}

// Qrcodejumpget
func (mProgram *MProgram) GetJumpQRCode(req ReqgetJumpQRCode) (res ResgetJumpQRCode, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getJumpQRCodeURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("qrcodejumpget Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// addJumpQRCode 增加或修改二维码规则
// 请求
type ReqAddJumpQRCode struct {
	IsEdit        int      `json:"is_edit"`         //小程序的app
	Prefix        string   `json:"prefix"`          //二维码规则
	Path          string   `json:"path"`            //小程序功能页面
	OpenVersion   int      `json:"open_version"`    //测试范围
	DebugUrl      []string `json:"debug_url"`       //测试链接，至多 5 个用于测试的二维码完整链接，此链接必须符合已填写的二维码规则。	增加或修改“扫普通二维码打开小程序”的二维码规则才需要传这个参数。
	PermitSubRule int      `json:"permit_sub_rule"` //是否独占符合二维码前缀匹配规则的所有子规 1 为不占用，2 为占用。查看详细规则	增加或修改“扫普通二维码打开小程序”的二维码规则才需要传这个参数
	Appid         string   `json:"appid"`           //扫了服务号二维码之后要跳转的小程序的appid。增加或修改“扫服务号二维码打开小程序”的二维码规则才需要传这个参数
}

// 返回
type ResAddJumpQRCode struct {
	util.CommonError
}

// AddJumpQRCode
func (mProgram *MProgram) AddJumpQRCode(req ReqAddJumpQRCode) (res ResAddJumpQRCode, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", AddJumpQRCodeURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("AddJumpQRCode Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// publishJumpQRCode 发布已设置的二维码规则
// 请求
type ReqPublishJumpQRCode struct {
	Prefix string `json:"prefix"` //二维码规则。如果是服务号，则是服务号的带参的二维码url
}

// 返回
type ResPublishJumpQRCode struct {
	util.CommonError
}

// PublishJumpQRCode
func (mProgram *MProgram) PublishJumpQRCode(req ReqPublishJumpQRCode) (res ResPublishJumpQRCode, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", PublishJumpQRCodeURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("PublishJumpQRCode Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// deleteJumpQRCode 删除已设置的二维码规则
// 请求
type ReqDeleteJumpQRCode struct {
	Prefix int    `json:"prefix"` //二维码规则
	Appid  string `json:"appid"`  //小程序appid
}

// 返回
type ResDeleteJumpQRCode struct {
	util.CommonError
}

// DeleteJumpQRCode
func (mProgram *MProgram) DeleteJumpQRCode(req ReqDeleteJumpQRCode) (res ResDeleteJumpQRCode, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", DeleteJumpQRCodeURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("DeleteJumpQRCode Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// downloadQRCodeText 获取校验文件名称及内容
// 返回
type ResDownloadQRCodeText struct {
	util.CommonError
	FileName    string `json:"file_name"`    //文件名称
	FileContent string `json:"file_content"` //文件内容
}

// DownloadQRCodeText
func (mProgram *MProgram) DownloadQRCodeText() (res ResDownloadQRCodeText, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", DownloadQRCodeTextURL, accessToken)
	response, err := utils.PostJson(uri, "{}")
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("DownloadQRCodeText Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getEffectiveServerDomain 获取发布后生效服务器域名列表
type ResGetEffectiveServerDomain struct {
	util.CommonError
	MpDomain        MpDomain        `json:"mp_domain"`        //通过公众平台配置的服务器域名列表
	ThirdDomain     ThirdDomain     `json:"third_domain"`     //通过第三方平台接口modify_domain 配置的服务器域名
	DirectDomain    DirectDomain    `json:"direct_domain"`    //通过“modify_domain_directly”接口配置的服务器域名列表
	EffectiveDomain EffectiveDomain `json:"effective_domain"` //最后提交代码或者发布上线后生效的域名列表
}
type MpDomain struct {
	Requestdomain   []string `json:"requestdomain"`   //request 合法域名
	Wsrequestdomain []string `json:"wsrequestdomain"` //socket 合法域名
	Uploaddomain    []string `json:"uploaddomain"`    //uploadFile 合法域名
	Downloaddomain  []string `json:"downloaddomain"`  //downloadFile 合法域名
	Udpdomain       []string `json:"udpdomain"`       //udp 合法域名
	Tcpdomain       []string `json:"tcpdomain"`       //tcp 合法域名
}

type ThirdDomain struct {
	Requestdomain   []string `json:"requestdomain"`   //request 合法域名
	Wsrequestdomain []string `json:"wsrequestdomain"` //socket 合法域名
	Uploaddomain    []string `json:"uploaddomain"`    //uploadFile 合法域名
	Downloaddomain  []string `json:"downloaddomain"`  //downloadFile 合法域名
	Udpdomain       []string `json:"udpdomain"`       //udp 合法域名
	Tcpdomain       []string `json:"tcpdomain"`       //tcp 合法域名
}
type DirectDomain struct {
	Requestdomain   []string `json:"requestdomain"`   //request 合法域名
	Wsrequestdomain []string `json:"wsrequestdomain"` //socket 合法域名
	Uploaddomain    []string `json:"uploaddomain"`    //uploadFile 合法域名
	Downloaddomain  []string `json:"downloaddomain"`  //downloadFile 合法域名
	Udpdomain       []string `json:"udpdomain"`       //udp 合法域名
	Tcpdomain       []string `json:"tcpdomain"`       //tcp 合法域名
}
type EffectiveDomain struct {
	Requestdomain   []string `json:"requestdomain"`   //request 合法域名
	Wsrequestdomain []string `json:"wsrequestdomain"` //socket 合法域名
	Uploaddomain    []string `json:"uploaddomain"`    //uploadFile 合法域名
	Downloaddomain  []string `json:"downloaddomain"`  //downloadFile 合法域名
	Udpdomain       []string `json:"udpdomain"`       //udp 合法域名
	Tcpdomain       []string `json:"tcpdomain"`       //tcp 合法域名
}

// GetEffectiveServerDomain
func (mProgram *MProgram) GetEffectiveServerDomain() (res ResGetEffectiveServerDomain, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getEffectiveServerDomainURL, accessToken)
	response, err := utils.PostJson(uri, "{}")
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetEffectiveServerDomain Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getEffectiveJumpDomain 获取发布后生效业务域名列表
type ResGetEffectiveJumpDomain struct {
	util.CommonError
	MpWebviewdomain        []string `json:"mp_webviewdomain"`        //通过公众平台配置的服务器域名列表
	ThirdWebviewdomain     []string `json:"third_webviewdomain"`     //通过第三方平台接口modifyServerDomain 配置的服务器域名
	DirectWebviewdomain    []string `json:"direct_webviewdomain"`    //通过modifyJumpDomainDirectly接口配置的业务域名列表
	EffectiveWebviewdomain []string `json:"effective_webviewdomain"` //最后提交代码或者发布上线后生效的域名列表
}

// GetEffectiveServerDomain
func (mProgram *MProgram) GetEffectiveJumpDomain() (res ResGetEffectiveJumpDomain, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getEffectiveJumpDomainURL, accessToken)
	response, err := utils.PostJson(uri, "{}")
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetEffectiveJumpDomain Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// bindTester 绑定体验者
// 请求
type ReqBindTester struct {
	Wechatid string `json:"wechatid"` //微信号
}

// 返回
type ResBindTester struct {
	util.CommonError
	Userstr string `json:"userstr"` //人员对应的唯一字符串
}

// BindTester
func (mProgram *MProgram) BindTester(req ReqBindTester) (res ResBindTester, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", BindTesterURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("BindTester Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// unbindTester 解除绑定体验者
// 请求
type ReqUnbindTester struct {
	Wechatid string `json:"wechatid"` //微信号
	Userstr  string `json:"userstr"`  //人员对应的唯一字符串， 可通过getTester接口获取人员对应的字符串
}

// 返回
type ResUnbindTester struct {
	util.CommonError
}

// UnbindTester
func (mProgram *MProgram) UnbindTester(req ReqUnbindTester) (res ResUnbindTester, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", UnbindTesterURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("UnbindTester Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getTester 获取体验者列表
// 请求
type ReqGetTester struct {
	Action string `json:"action"` //填 "get_experiencer" 即可
}

// 返回
type ResGetTester struct {
	util.CommonError
	Members []Members `json:"members"` //人员信息列表
}
type Members struct {
	Userstr string `json:"userstr"` //人员对应的唯一字符串
}

// GetTester
func (mProgram *MProgram) GetTester(req ReqGetTester) (res ResGetTester, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", GetTesterURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("GetTester Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// setCodeAuditQuota 查询服务商审核额度
// 返回
type ResSetCodeAuditQuota struct {
	util.CommonError
	Rest         int `json:"rest"`          //quota剩余值
	Limit        int `json:"limit"`         //当月分配quota
	SpeedupRest  int `json:"speedup_rest"`  //剩余加急次数
	SpeedupLimit int `json:"speedup_limit"` //当月分配加急次数
}

func (mProgram *MProgram) SetCodeAuditQuota() (res ResSetCodeAuditQuota, err error) {
	var accessToken string
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", setCodeAuditQuotaURL, accessToken)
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
		err = fmt.Errorf("SetCodeAuditQuota Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// applyPrivacyInterface 申请地理位置接口
// 请求
type ReqApplyPrivacyInterface struct {
	ApiName   string   `json:"api_name"`   //申请的 api 英文名，例如wx.choosePoi，严格区分大小写
	Content   string   `json:"content"`    //申请说原因，不超过300个字符；需要以utf-8编码提交，否则会出现审核失败
	UrlList   []string `json:"url_list"`   //(辅助网页)例如，上传官网网页链接用于辅助审核
	PicList   []string `json:"pic_list"`   //	(辅助图片)填写图片的url ，最多10个
	VideoList []string `json:"video_list"` //(辅助视频)填写视频的链接 ，最多支持1个；视频格式只支持mp4格式
}

// 返回
type ResApplyPrivacyInterface struct {
	util.CommonError
	AuditId int `json:"audit_id"` //审核id
}

// ApplyPrivacyInterface
func (mProgram *MProgram) ApplyPrivacyInterface(req ReqApplyPrivacyInterface) (res ResApplyPrivacyInterface, err error) {
	accessToken, err := mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", applyPrivacyInterfaceURL, accessToken)
	response, err := util.PostJSON(uri, req)
	if err != nil {
		return
	}
	err = json.Unmarshal(response, &res)
	if err != nil {
		return
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf("ApplyPrivacyInterface Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

// -----------------------------------------------------------------------------------------------------------------
// getPrivacyInterface 获取地理位置接口列表
// 返回
type ResGetPrivacyInterface struct {
	util.CommonError
	InterfaceList []InterfaceList `json:"interface_list"` //地理位置相关隐私接口
}
type InterfaceList struct {
	ApiName    string `json:"api_name"`    //	api 英文名
	ApiChName  string `json:"api_ch_name"` //	api 中文名
	ApiDesc    string `json:"api_desc"`    //	api描述
	ApplyTime  int    `json:"apply_time"`  //申请时间 ，该字段发起申请后才会有
	Status     int    `json:"status"`      //	接口状态，该字段发起申请后才会有
	AuditId    int    `json:"audit_id"`    //申请单号，该字段发起申请后才会有
	FailReason string `json:"fail_reason"` //申请被驳回原因或者无权限，该字段申请驳回时才会有
	ApiLink    string `json:"api_link"`    //api文档链接
	GroupName  string `json:"group_name"`  //分组名
}

func (mProgram *MProgram) GetPrivacyInterface() (res ResGetPrivacyInterface, err error) {
	var accessToken string
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return
	}
	uri := fmt.Sprintf("%s?access_token=%s", getPrivacyInterfaceURL, accessToken)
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
		err = fmt.Errorf("GetPrivacyInterface Error , errcode=%d , errmsg=%s", res.ErrCode, res.ErrMsg)
		return
	}
	return
}

type ReqGetGenerateUrlLink struct {
	Path  string `json:"path"`
	Query string `json:"query"`
}

type ResGetGenerateUrlLink struct {
	util.CommonError
	UrlLink string `json:"url_link"`
}

func (mProgram *MProgram) GetGenerateUrlLink(req ReqGetGenerateUrlLink) (res ResGetGenerateUrlLink, err error) {
	var (
		accessToken string
	)
	accessToken, err = mProgram.GetAccessToken()
	if err != nil {
		return res, err
	}
	marshalData, _ := json.Marshal(req)
	url := fmt.Sprintf("%v?access_token=%v", getGenerateUrlLink, accessToken)
	dataByte, err := utils.PostJson(url, string(marshalData))
	json.Unmarshal(dataByte, &res)
	return res, err
}
