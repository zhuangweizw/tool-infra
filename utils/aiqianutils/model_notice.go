package aiqianutils

// 异步通知参数

// 个人实名认证接收参数
type AuthenticationPersonalRequest struct {
	Sign         string `json:"sign"`         // 签名字符串
	Signature    string `json:"signature"`    // 新版签名字符串
	Result       int    `json:"result"`       // 认证结果
	SerialNo     string `json:"serialNo"`     // 实名认证流水号
	Type         string `json:"type"`         // 实名认证类型
	Msg          string `json:"msg"`          // 文本消息
	BizID        string `json:"bizId"`        // 业务方自定义业务ID
	Timestamp    string `json:"timestamp"`    // 回调时间戳
	FinishedTime string `json:"finishedTime"` // 认证时间戳
	Action       string `json:"action"`       // 动作
	UserType     int64  `json:"userType"`     // 用户类型
	Name         string `json:"name"`         // 企业名称或个人姓名
	IdNo         string `json:"idNo"`         // 证件号
}

// 企业实名认证接收参数
type AuthenticationEnterpriseRequest struct {
	Sign         string `json:"sign"`            // 签名字符串
	Result       int    `json:"result"`          // 认证结果 1:认证成功, 2:认证失败
	SerialNo     string `json:"serialNo"`        // 实名认证流水号
	Type         string `json:"type"`            // 实名认证类型
	Msg          string `json:"msg"`             // 文本消息
	BizId        string `json:"bizId,omitempty"` // 业务方自定义业务ID，可选字段
	Timestamp    string `json:"timestamp"`       // 回调时间戳
	FinishedTime string `json:"finishedTime"`    // 认证时间戳
	Action       string `json:"action"`          // 固定值 authFinished
	UserType     int64  `json:"userType"`        // 用户类型：1.企业，2.个人
	Name         string `json:"name"`            // 企业名称或个人姓名
	IdNo         string `json:"idNo"`            // 证件号
}

// 合同签署完成后（合同状态 status=2）回调通知地址
type ContractNotifyUrlRequest struct {
	Action       string `json:"action"`       // 签署完成标识
	ContractNo   string `json:"contractNo"`   // 合同编号
	Status       string `json:"status"`       // 合同状态
	SignTime     string `json:"signTime"`     // 签署完成时间
	Timestamp    string `json:"timestamp"`    // 签署完成时间戳
	ValidityTime string `json:"validityTime"` // 合同过期时间
	Sign         string `json:"sign"`         // 签名
}

// 合同状态 status=3:过期、4:拒签、-3:失败, 回调通知地址，
type ContractCallbackUrlRequest struct {
	ContractNo   string `json:"contractNo"`   // 合同编号
	Status       string `json:"status"`       // 合同状态
	ValidityTime string `json:"validityTime"` // 合同过期时间
	Sign         string `json:"sign"`         // 签名
}

// 某个用户签署完成（用户签署状态 signStatus=2）之后回调地址
type ContractUserNotifyUrlRequest struct {
	Account      string `json:"account"`      // 用户唯一识别号
	Action       string `json:"action"`       // 签署动作，固定为 "signCompleted"
	ContractNo   string `json:"contractNo"`   // 合同编号
	Status       string `json:"status"`       // 合同状态
	SignTime     string `json:"signTime"`     // 签署完成时间
	Timestamp    string `json:"timestamp"`    // 签署完成时间戳
	ValidityTime string `json:"validityTime"` // 合同过期时间
	Sign         string `json:"sign"`         // 签名
	SignMark     string `json:"signMark"`     // 业务系统传递的唯一标识（自定义业务编号）
	Remark       string `json:"remark"`       // 若被拒签则会返回拒签原因，拒签原因不参与签名
}
