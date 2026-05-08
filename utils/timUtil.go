package utils

import (
	"bytes"
	"compress/zlib"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/sirupsen/logrus"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

type Tim struct {
	AppId     int
	SecretKey string
	Expire    int
}

// appId int,secretKey string,expire int,
func (tim *Tim) GenSig(identifier string, userbuf []byte) (string, error) {
	currTime := time.Now().Unix()
	var sigDoc map[string]interface{}
	sigDoc = make(map[string]interface{})
	sigDoc["TLS.ver"] = "2.0"
	sigDoc["TLS.identifier"] = identifier
	sigDoc["TLS.sdkappid"] = tim.AppId
	sigDoc["TLS.expire"] = tim.Expire
	sigDoc["TLS.time"] = currTime
	var base64UserBuf string
	if nil != userbuf {
		base64UserBuf = base64.StdEncoding.EncodeToString(userbuf)
		sigDoc["TLS.userbuf"] = base64UserBuf
		sigDoc["TLS.sig"] = hmacsha256(tim.AppId, tim.SecretKey, identifier, currTime, tim.Expire, &base64UserBuf)
	} else {
		sigDoc["TLS.sig"] = hmacsha256(tim.AppId, tim.SecretKey, identifier, currTime, tim.Expire, nil)
	}

	data, err := json.Marshal(sigDoc)
	if err != nil {
		logrus.Errorf("IM签名失败:%+v", err)
		return "", err
	}

	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	w.Write(data)
	w.Close()
	return base64urlEncode(b.Bytes()), nil
}

func hmacsha256(sdkappid int, key string, identifier string, currTime int64, expire int, base64UserBuf *string) string {
	var contentToBeSigned string
	contentToBeSigned = "TLS.identifier:" + identifier + "\n"
	contentToBeSigned += "TLS.sdkappid:" + strconv.Itoa(sdkappid) + "\n"
	contentToBeSigned += "TLS.time:" + strconv.FormatInt(currTime, 10) + "\n"
	contentToBeSigned += "TLS.expire:" + strconv.Itoa(expire) + "\n"
	if nil != base64UserBuf {
		contentToBeSigned += "TLS.userbuf:" + *base64UserBuf + "\n"
	}

	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(contentToBeSigned))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func base64urlEncode(data []byte) string {
	str := base64.StdEncoding.EncodeToString(data)
	str = strings.Replace(str, "+", "*", -1)
	str = strings.Replace(str, "/", "-", -1)
	str = strings.Replace(str, "=", "_", -1)
	return str
}

func base64urlDecode(str string) ([]byte, error) {
	str = strings.Replace(str, "_", "=", -1)
	str = strings.Replace(str, "-", "/", -1)
	str = strings.Replace(str, "*", "+", -1)
	return base64.StdEncoding.DecodeString(str)
}

// REST API
type RestApi struct {
	AppId         string
	AdminUserName string
	AdminUserSig  string
}

// 生成接口地址
func buildInterfaceUrl(url string, sdkappid string, identifier string, usersig string) string {
	random := rand.Int31() //随机数
	url = fmt.Sprintf("%v?sdkappid=%v&identifier=%v&usersig=%v&random=%v&contenttype=json", url, sdkappid, identifier, usersig, random)
	return url
}

// 通用结构体
type MsgBody struct {
	MsgType    string         `json:"MsgType"` //TIM 消息对象类型，目前支持的消息对象包括：TIMTextElem(文本消息)，TIMFaceElem(表情消息)，TIMLocationElem(位置消息)，TIMCustomElem(自定义消息)
	MsgContent MsgBodyContent //对于每种 MsgType 用不同的 MsgContent 格式，具体可参考 消息格式描述
}
type MsgBodyContent struct {
	Text string `json:"Text"`
}
type ProfileItem struct {
	Tag   string `json:"Tag"`
	Value string `json:"Value"`
}
type UserProfileItem struct {
	ToAccount   string `json:"To_Account"`
	ProfileItem []ProfileItem
	ResultCode  int    `json:"ResultCode"`
	ResultInfo  string `json:"ResultInfo"`
}

/*
字段名称							类型		描述				更新时有 Push	备注
Tag_Profile_IM_Nick				string	昵称				有				长度不得超过500个字节
Tag_Profile_IM_Gender			string	性别				有				Gender_Type_Unknown：没设置性别
																		Gender_Type_Female：女性
																		Gender_Type_Male：男性
Tag_Profile_IM_BirthDay			uint32	生日				有				推荐用法：20190419
Tag_Profile_IM_Location			string	所在地			有				长度不得超过16个字节，推荐用法如下：
																		App 本地定义一套数字到地名的映射关系
																		后台实际保存的是4个 uint32_t 类型的数字
																		其中第一个 uint32_t 表示国家
																		第二个 uint32_t 用于表示省份
																		第三个 uint32_t 用于表示城市
																		第四个 uint32_t 用于表示区县
Tag_Profile_IM_SelfSignature	string	个性签名			有				长度不得超过500个字节
Tag_Profile_IM_AllowType		string	加好友验证方式	有				AllowType_Type_NeedConfirm：需要经过自己确认才能添加自己为好友
																		AllowType_Type_AllowAny：允许任何人添加自己为好友
																		AllowType_Type_DenyAny：不允许任何人添加自己为好友
Tag_Profile_IM_Language			uint32	语言	有			无
Tag_Profile_IM_Image			string	头像URL			有				长度不得超过500个字节
Tag_Profile_IM_MsgSettings		uint32	消息设置			有				标志位：
																		Bit0：置0表示接收消息，置1则不接收消息
Tag_Profile_IM_AdminForbidType	string	管理员禁止加好友标识	有			AdminForbid_Type_None：默认值，允许加好友
																		AdminForbid_Type_SendOut：禁止该用户发起加好友请求
																		Tag_Profile_IM_Level	uint32	等级	有	通常一个 UINT-8 数据即可保存一个等级信息
																		您可以考虑拆分保存，从而实现多种角色的等级信息
Tag_Profile_IM_Role				uint32	角色				有				通常一个 UINT-8 数据即可保存一个角色信息
																		您可以考虑拆分保存，从而保存多种角色信息
*/

// 导入单个账号
type AccountImportRequest struct {
	Identifier string `json:"Identifier"` //用户名，长度不超过32字节
	Nick       string `json:"Nick"`       //用户昵称
	FaceUrl    string `json:"FaceUrl"`    //用户头像 URL
}
type AccountImportResult struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorCode    int    `json:"ErrorCode"`
	ErrorInfo    string `json:"ErrorInfo"`
}

func (restApi *RestApi) AccountImport(data *AccountImportRequest) (err error) {
	var accountImportUrl = buildInterfaceUrl("https://console.tim.qq.com/v4/im_open_login_svc/account_import", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res AccountImportResult

	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(accountImportUrl, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	return
}

// 拉取资料
type PortraitGetRequset struct {
	ToAccount []string `json:"To_Account"`
	TagList   []string `json:"TagList"`
}
type PortraitGetResult struct {
	UserProfileItem []UserProfileItem
	FailAccount     []string `json:"Fail_Account"`
	ActionStatus    string   `json:"ActionStatus"`
	ErrorCode       int      `json:"ErrorCode"`
	ErrorInfo       string   `json:"ErrorInfo"`
	ErrorDisplay    string   `json:"ErrorDisplay"`
}

func (restApi *RestApi) PortraitGet(data *PortraitGetRequset) (res *PortraitGetResult, err error) {
	var portraitGetUrl = buildInterfaceUrl("https://console.tim.qq.com/v4/profile/portrait_get", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)

	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(portraitGetUrl, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	return
}

// 设置资料
type PortraitSetRequset struct {
	FromAccount string        `json:"From_Account"` //必填	需要设置该 UserID 的资料
	ProfileItem []ProfileItem //必填	待设置的用户的资料对象数组，数组中每一个对象都包含了 Tag 和 Value
}
type PortraitSetResult struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorCode    int    `json:"ErrorCode"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorDisplay string `json:"ErrorDisplay"`
}

func (restApi *RestApi) PortraitSet(data *PortraitSetRequset) (err error) {
	var portraitSetUrl = buildInterfaceUrl("https://console.tim.qq.com/v4/profile/portrait_set", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res PortraitSetResult

	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(portraitSetUrl, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	return
}

// 查询账号在线状态
type QueryOnlineStatusRequest struct {
	ToAccount []string `json:"To_Account"` //必填	需要查询在线状态的 UserID
}

type QueryOnlineStatusResult struct {
	ActionStatus string        `json:"ActionStatus"`
	ErrorInfo    string        `json:"ErrorInfo"`
	ErrorCode    int           `json:"ErrorCode"`
	QueryResult  []QueryResult `json:"QueryResult"`
}

type QueryResult struct {
	To_Account string `json:"To_Account"`
	Status     string `json:"Status"` //返回的用户状态，目前支持的状态有：		前台运行状态（Online）：客户端登录后和即时通信 IM 后台有长连接		后台运行状态（PushOnline）：iOS 和 Android 进程被 kill 或因网络问题掉线，进入 PushOnline 状态，此时仍然可以接收消息的离线推送。客户端切到后台，但是进程未被手机操作系统 kill 掉时，此时状态仍是 Online		未登录状态（Offline）：客户端主动退出登录或者客户端自上一次登录起7天之内未登录过		如果用户是多终端登录，则只要有一个终端的状态是 Online ，该字段值就是 Online
}

func (restApi *RestApi) QueryOnlineStatus(data *QueryOnlineStatusRequest) (queryResults []QueryResult, err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/openim/query_online_status", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res QueryOnlineStatusResult

	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(url, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}

	queryResults = res.QueryResult
	return
}

// 单发单聊消息
type SendMsgRequest struct {
	SyncOtherMachine int    `json:"SyncOtherMachine"` //选填 若不希望将消息同步至 From_Account，则 SyncOtherMachine 填写2；若希望将消息同步至 From_Account，则 SyncOtherMachine 填写1。
	FromAccount      string `json:"From_Account"`     //选填	消息发送方 UserID（用于指定发送消息方帐号）
	ToAccount        string `json:"To_Account"`       //必填	消息接收方 UserID
	MsgLifeTime      int    `json:"MsgLifeTime"`      //选填	消息离线保存时长（单位：秒），最长为7天（604800秒） 若设置该字段为0，则消息只发在线用户，不保存离线 若设置该字段超过7天（604800秒），仍只保存7天 若不设置该字段，则默认保存7天
	MsgRandom        int32  `json:"MsgRandom"`        //必填	消息随机数，由随机函数产生，用于后台定位问题
	MsgTimeStamp     int64  `json:"MsgTimeStamp"`     //选填	消息时间戳，UNIX 时间戳（单位：秒）
	//ForbidCallbackControl []string                         // 消息回调禁止开关，只对本条消息有效，ForbidBeforeSendMsgCallback 表示禁止发消息前回调，ForbidAfterSendMsgCallback 表示禁止发消息后回调
	MsgBody []MsgBody
}
type SendMsgResult struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
	MsgTime      int    `json:"MsgTime"`
	MsgKey       string `json:"MsgKey"`
}

func (restApi *RestApi) SendMsg(data *SendMsgRequest) (err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/openim/sendmsg", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res SendMsgResult

	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(url, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	return
}

// 在群组中发送系统通知
type SendGroupMsgRequest struct {
	GroupId        string    `json:"GroupId"`
	Random         int32     `json:"Random"` //必填，无符号32位整数（取值范围：0 - 4294967295）。如果5分钟内两条消息的内容和 Random 随机值都相同的情况下，后一条消息将被当做重复消息而丢弃。
	MsgBody        []MsgBody `json:"MsgBody"`
	From_Account   string    `json:"From_Account"`   //选填，消息来源账号，选填。如果不填写该字段，则默认消息的发送者为调用该接口时使用的 App 管理员账号。除此之外，App 亦可通过该字段“伪造”消息的发送者，从而实现一些特殊的功能需求。需要注意的是，如果指定该字段，必须要确保字段中的账号是存在的，该账号可以不是群成员。
	SendMsgControl []string  `json:"SendMsgControl"` //选填，消息发送权限，NoLastMsg 只对单条消息有效，表示不更新最近联系人会话；NoMsgCheck表示开启云端审核后，该条消息不送审；NoUnread 不计未读，只对单条消息有效。（如果该消息 OnlineOnlyFlag 设置为1，则不允许使用该字段。）
}
type SendGroupMsgResult struct {
	ActionStatus  string `json:"ActionStatus"`
	ErrorInfo     string `json:"ErrorInfo"`
	ErrorCode     int    `json:"ErrorCode"`
	MsgTime       int    `json:"MsgTime"`
	MsgSeq        int64  `json:"MsgSeq"`
	MsgDropReason string `json:"MsgDropReason"`
}

func (restApi *RestApi) SendGroupMsg(data *SendGroupMsgRequest) (err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/group_open_http_svc/send_group_msg", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res SendGroupMsgResult

	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(url, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	return
}

// 在群组中发送系统通知
type SendGroupSystemNotificationRequest struct {
	GroupId string `json:"GroupId"`
	//ToMembersAccount []string `json:"ToMembers_Account"`
	Content string `json:"Content"`
	//TopicId          string   `json:"TopicId"`
}
type SendGroupSystemNotificationResult struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
}

func (restApi *RestApi) SendGroupSystemNotification(data *SendGroupSystemNotificationRequest) (err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/group_open_http_svc/send_group_system_notification", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res SendGroupSystemNotificationResult

	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(url, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	return
}

// 查询聊天信息
type GetRoamMsgRequest struct {
	FromAccount string `json:"From_Account"`
	ToAccount   string `json:"To_Account"`
	MaxCnt      int8   `json:"MaxCnt"`
	MinTime     int64  `json:"MinTime"`
	MaxTime     int64  `json:"MaxTime"`
	LastMsgKey  string `json:"LastMsgKey"`
}
type GetRoamMsgResult struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int8   `json:"ErrorCode"`
	Complete     int8   `json:"Complete"`
	MsgCnt       int8   `json:"MsgCnt"`
	LastMsgTime  int64  `json:"LastMsgTime"`
	LastMsgKey   string `json:"LastMsgKey"`
	MsgList      []GetRoamMsgResultMsg
}
type GetRoamMsgResultMsg struct {
	FromAccount  string `json:"From_Account"`
	ToAccount    string `json:"To_Account"`
	MsgSeq       int64  `json:"MsgSeq"`
	MsgRandom    int64  `json:"MsgRandom"`
	MsgTimeStamp int64  `json:"MsgTimeStamp"`
	MsgFlagBits  int8   `json:"MsgFlagBits"`
	MsgKey       string `json:"MsgKey"`
	MsgBody      []MsgBody
}

// 查询聊天信息
func (restApi *RestApi) GetRoamMsg(data *GetRoamMsgRequest) (msgList []GetRoamMsgResultMsg, err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/openim/admin_getroammsg", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res GetRoamMsgResult
	for {
		dataByte, _ := json.Marshal(data)
		dataJson := string(dataByte)
		resByte, err1 := PostJson(url, dataJson)
		if err1 != nil {
			err = err1
			return
		}

		if err = json.Unmarshal(resByte, &res); err != nil {
			return
		}

		for _, msg := range res.MsgList {
			msgList = append(msgList, msg)
		}

		if res.Complete == 1 {
			break
		}

		//如果需要续拉
		data.MaxTime = res.LastMsgTime
		data.LastMsgKey = res.LastMsgKey
	}
	return
}

type GetAppidGroupListRequest struct {
	Limit int `json:"Limit"` //选填	本次获取的群组 ID 数量的上限，不得超过 10000。如果不填，默认为最大值 10000
	//Next      int    `json:"Next"`      //选填	群太多时分页拉取标志，第一次填0，以后填上一次返回的值，返回的 Next 为0代表拉完了
	GroupType string `json:"GroupType"` //选填	如果仅需要返回特定群组形态的群组，可以通过 GroupType 进行过滤，但此时返回的 TotalCount 的含义就变成了 App 中属于该群组形态的群组总数。不填为获取所有类型的群组。//群组形态包括 Public（公开群），Private（即 Work，好友工作群），ChatRoom（即 Meeting，会议群），AVChatRoom（音视频聊天室），BChatRoom（在线成员广播大群）和社群（Community）
}

type GetAppidGroupListResult struct {
	ActionStatus string    `json:"ActionStatus"`
	ErrorInfo    string    `json:"ErrorInfo"`
	ErrorCode    int       `json:"ErrorCode"`
	TotalCount   int       `json:"TotalCount"`
	GroupIdList  []GroupId `json:"GroupIdList"`
	Next         int       `json:"Next"`
}

type GroupId struct {
	GroupId string `json:"GroupId"`
}

// 获取 App 中的所有群组
func (restApi *RestApi) GetAppidGroupList(data *GetAppidGroupListRequest) (groupIdList []GroupId, err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/group_open_http_svc/get_appid_group_list", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res GetAppidGroupListResult
	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(url, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	groupIdList = res.GroupIdList
	return
}

type GetGroupInfoRequest struct {
	GroupIdList []string `json:"GroupIdList"` //必填 需要拉取的群组列表
}
type GetGroupInfoResult struct {
	ActionStatus string      `json:"ActionStatus"`
	ErrorInfo    string      `json:"ErrorInfo"`
	ErrorCode    int         `json:"ErrorCode"`
	GroupInfo    []GroupInfo `json:"GroupInfo"`
}
type GroupInfo struct {
	GroupId          string `json:"GroupId"`
	ErrorCode        int    `json:"ErrorCode"`
	ErrorInfo        string `json:"ErrorInfo"`
	Type             string `json:"Type"`
	Name             string `json:"Name"`
	Appid            int    `json:"Appid"`
	Introduction     string `json:"Introduction"`
	Notification     string `json:"Notification"`
	FaceUrl          string `json:"FaceUrl"`
	OwnerAccount     string `json:"Owner_Account"`
	CreateTime       int    `json:"CreateTime"`
	LastInfoTime     int    `json:"LastInfoTime"`
	LastMsgTime      int    `json:"LastMsgTime"`
	NextMsgSeq       int    `json:"NextMsgSeq"`
	MemberNum        int    `json:"MemberNum"`
	MaxMemberNum     int    `json:"MaxMemberNum"`
	ApplyJoinOption  string `json:"ApplyJoinOption"`
	MuteAllMember    string `json:"MuteAllMember"`
	InviteJoinOption string `json:"InviteJoinOption"`
	AppDefinedData   []struct {
		Key   string `json:"Key"`
		Value string `json:"Value"`
	} `json:"AppDefinedData"`
	MemberList []struct {
		MemberAccount        string `json:"Member_Account"`
		Role                 string `json:"Role"`
		JoinTime             int    `json:"JoinTime"`
		MsgSeq               int    `json:"MsgSeq"`
		MsgFlag              string `json:"MsgFlag"`
		LastSendMsgTime      int    `json:"LastSendMsgTime"`
		MuteUntil            int    `json:"MuteUntil"`
		AppMemberDefinedData []struct {
			Key   string `json:"Key"`
			Value string `json:"Value"`
		} `json:"AppMemberDefinedData"`
	} `json:"MemberList"`
}

// 获取群详细资料
func (restApi *RestApi) GetGroupInfo(data *GetGroupInfoRequest) (groupInfo []GroupInfo, err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/group_open_http_svc/get_group_info", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res GetGroupInfoResult
	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(url, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	groupInfo = res.GroupInfo
	return
}

type CreateGroupRequest struct {
	//OwnerAccount    string   `json:"Owner_Account"`   // 群主的 UserId（选填）
	Type string `json:"Type"` // 群组类型：Private/Public/ChatRoom/AVChatRoom/Community
	Name string `json:"Name"` // 群名称（必填）
	//Introduction    string   `json:"Introduction"`    // 群简介（选填）
	//Notification    string   `json:"Notification"`    // 群公告（选填）
	//FaceUrl         string   `json:"FaceUrl"`         // 群头像 URL（选填）
	//MaxMemberCount  int64    `json:"MaxMemberCount"`  // 最大群成员数量（选填）
	//ApplyJoinOption string   `json:"ApplyJoinOption"` // 申请加群处理方式（选填）
	GroupId    string   `json:"GroupId"`    // 用户自定义群组 ID（选填）
	MemberList []Member `json:"MemberList"` // 初始群成员列表，最多100个（选填）
}

type Member struct {
	MemberAccount string `json:"Member_Account"`
	Role          string `json:"Role"`     // 赋予该成员的身份，目前备选项只有 Admin（选填）  //群内身份，包括 Owner 群主、Admin 群管理员以及 Member 群成员
	JoinTime      int64  `json:"JoinTime"` //入群时间
	NameCard      string `json:"NameCard"` //群名片	可读可写。最长50字节，不可调整
}

type CreateGroupResult struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
	GroupId      string `json:"GroupId"`
}

// 创建群组
func (restApi *RestApi) CreateGroup(data *CreateGroupRequest) (groupId string, err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/group_open_http_svc/create_group", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res CreateGroupResult
	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(url, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	groupId = res.GroupId
	return
}

type DestroyGroupRequest struct {
	GroupId string `json:"GroupId"` // 用户自定义群组 ID
}

type DestroyGroupResult struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorInfo    string `json:"ErrorInfo"`
	ErrorCode    int    `json:"ErrorCode"`
}

// 解散群组
func (restApi *RestApi) DestroyGroup(data *DestroyGroupRequest) (err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/group_open_http_svc/destroy_group", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res DestroyGroupResult
	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(url, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	return
}

type GetOnlineMemberNumRequest struct {
	OwnerAccount    string   `json:"Owner_Account"`   // 群主的 UserId（选填）
	Type            string   `json:"Type"`            // 群组类型：Private/Public/ChatRoom/AVChatRoom/Community
	Name            string   `json:"Name"`            // 群名称（必填）
	Introduction    string   `json:"Introduction"`    // 群简介（选填）
	Notification    string   `json:"Notification"`    // 群公告（选填）
	FaceUrl         string   `json:"FaceUrl"`         // 群头像 URL（选填）
	MaxMemberCount  int64    `json:"MaxMemberCount"`  // 最大群成员数量（选填）
	ApplyJoinOption string   `json:"ApplyJoinOption"` // 申请加群处理方式（选填）
	GroupId         string   `json:"GroupId"`         // 用户自定义群组 ID（选填）
	MemberList      []Member `json:"MemberList"`      // 初始群成员列表，最多100个（选填）
}

type GetOnlineMemberNumResult struct {
	ActionStatus    string `json:"ActionStatus"`
	ErrorInfo       string `json:"ErrorInfo"`
	ErrorCode       int    `json:"ErrorCode"`
	OnlineMemberNum string `json:"OnlineMemberNum"`
}

// 获取直播群在线人数
func (restApi *RestApi) GetOnlineMemberNum(data *GetOnlineMemberNumRequest) (onlineMemberNum string, err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/group_open_http_svc/get_online_member_num", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res GetOnlineMemberNumResult
	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(url, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	onlineMemberNum = res.OnlineMemberNum
	return
}

type ModifyGroupMemberInfoRequest struct {
	GroupId       string `json:"GroupId"`        // 要操作的群组（必填）
	MemberAccount string `json:"Member_Account"` // 要操作的群成员（必填）
	Role          string `json:"Role"`           // Admin设置管理员 Member取消管理员
	//MsgFlag       string `json:"MsgFlag"`        //AcceptAndNotify、Discard或者AcceptNotNotify，消息屏蔽类型  AcceptAndNotify 代表接收并提示消息，Discard 代表不接收也不提示消息，AcceptNotNotify 代表接收消息但不提示。
	//NameCard      string `json:"NameCard"`       //群名片（最大不超过50个字节）
	//ShutUpTime    int    `json:"ShutUpTime"`     //需禁言时间，单位为秒，0表示取消禁言
}

type ModifyGroupMemberInfoResult struct {
	ActionStatus string `json:"ActionStatus"`
	ErrorCode    int    `json:"ErrorCode"`
	ErrorInfo    string `json:"ErrorInfo"`
}

// 修改群成员资料 (AVChatRoom（直播群）不存储群成员资料，所以不能修改成员资料。只能修改管理员和群主的成员资料，修改普通成员资料时会返回10007错误。)
func (restApi *RestApi) ModifyGroupMemberInfo(data *ModifyGroupMemberInfoRequest) (err error) {
	var url = buildInterfaceUrl("https://console.tim.qq.com/v4/group_open_http_svc/modify_group_member_info", restApi.AppId, restApi.AdminUserName, restApi.AdminUserSig)
	var res ModifyGroupMemberInfoResult
	dataByte, _ := json.Marshal(data)
	dataJson := string(dataByte)
	resByte, err1 := PostJson(url, dataJson)
	if err1 != nil {
		err = err1
		return
	}

	if err = json.Unmarshal(resByte, &res); err != nil {
		return
	}

	if res.ErrorCode > 0 {
		err = fmt.Errorf(res.ErrorInfo)
		return
	}
	return
}
