package lianlianmchutils

// 二级商户开户结果异步通知
type PlatformSubMchApplyNotifyRequest struct {
	TxnSeqno     string   `json:"txn_seqno"`     //准入单号
	PlatformID   string   `json:"platform_id"`   //平台商户号
	MchID        string   `json:"mch_id"`        //二级商户号
	OutUserNo    string   `json:"out_user_no"`   //外部用户号
	UserID       string   `json:"user_id"`       //内部用户号
	BankInfo     BankInfo `json:"bank_info"`     //银行信息
	AuthURL      string   `json:"auth_url"`      //认证链接
	Status       string   `json:"status"`        //状态 枚举值:	NORMAL	PAUSE	CANCEL	ACTIVATE_PENDING_NEW	REJECTED
	Remark       string   `json:"remark"`        //备注
	FailReason   string   `json:"fail_reason"`   //失败原因
	RetCode      string   `json:"ret_code"`      //应答码
	RetMsg       string   `json:"ret_msg"`       //应答信息
	PlatformTxno string   `json:"platform_txno"` //驳回时返回
}

// 定义嵌套的结构体BankInfo
type BankInfo struct {
	BankName        string `json:"bank_name"`         //银行名称
	BankNo          string `json:"bank_no"`           //银行编码
	BranchBankName  string `json:"branch_bank_name"`  //开户支行
	BranchBankNo    string `json:"branch_bank_no"`    //联行号
	AcctType        string `json:"acct_type"`         //账户类型
	BankAccountName string `json:"bank_account_name"` //账户名称
	BankAccountNo   string `json:"bank_account_no"`   //账户
}

// 付款异步通知
type PaySyncNotifyRequest struct {
	MchID           string           `json:"mch_id"`
	PayMethodInfos  []PayMethodInfos `json:"pay_method_infos"`
	TxnSeqno        string           `json:"txn_seqno"`
	PlatformTxno    string           `json:"platform_txno"`
	OrderAmount     string           `json:"order_amount"`
	TxnStatus       string           `json:"txn_status"`
	AccountDate     string           `json:"account_date"`
	ChnlTxno        string           `json:"chnl_txno"`
	ChnlUserID      string           `json:"chnl_user_id"`
	ChnlReqSerialID string           `json:"chnl_req_serialId"`
	OrderInfo       string           `json:"order_info"`
	PayInfo         PayInfo          `json:"pay_info"`
	PayeeInfos      []PayeeInfos     `json:"payee_infos"`
	ExtendInfo      string           `json:"extend_info"`
	SuccessTime     string           `json:"success_time"`
}

type PayMethodInfos struct {
	Amount  string `json:"amount"`
	PayType string `json:"pay_type"`
}

type PayInfo struct {
	PayMode   string `json:"pay_mode"`
	CardType  string `json:"card_type"`
	PayerType string `json:"payer_type"`
	PayerUID  string `json:"payer_uid"`
}

type PayeeInfos struct {
	PayeeUID    string `json:"payee_uid"`
	PayeeType   string `json:"payee_type"`
	PayeeAmount string `json:"payee_amount"`
	PayeeMemo   string `json:"payee_memo"`
}
