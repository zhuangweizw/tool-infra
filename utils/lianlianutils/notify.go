package lianlianutils

// 个人开发异步通知
// UserStatus
// ACTIVATE_PENDING :已登记或开户失败（原待激活）
// NORMAL :正常
// ACTIVATE_PENDING_NEW :待激活
// REMITTANCE_VALID_PENDING :待打款验证(合作银行是华通银行时需要)
// BANK_CHECKING_AFTER_REMITTANCE_VALID :打款验证完成，待银行审核
// NORMAL是审核通过，ACTIVATE_PENDING是审核未通过，ACTIVATE_PENDING_NEW是待激活开户成功。
type OpenacctIndividualNotifyRequest struct {
	OidPartner      string       `json:"oid_partner"`       //必传.商户号，ACCP系统分配给平台商户的唯一编号。
	UserId          string       `json:"user_id"`           //必传.用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户。由商户自定义。
	TxnSeqno        string       `json:"txn_seqno"`         //必传.商户系统唯一交易流水号。由商户自定义。
	AccpTxno        string       `json:"accp_txno"`         //必传.ACCP系统交易单号。
	OidUserno       string       `json:"oid_userno"`        //必传.ACCP系统用户编号。用户注册成功后ACCP系统返回的用户编号。
	UserStatus      string       `json:"user_status"`       //必传.用户状态。
	BankOpenFlag    string       `json:"bank_open_flag"`    //必传.银行开户标志。
	LinkedAgrtno    string       `json:"linked_agrtno"`     //绑卡协议号
	Remark          string       `json:"remark"`            //必传.备注。开户失败时，该字段内容是失败原因。
	BankAccount     string       `json:"bank_account"`      //合作银行账号。ACCP合作银行账户
	ContractSignUrl string       `json:"contract_sign_url"` //签约链接
	AccountInfo     NAccountInfo `json:"account_info"`      //账户等级信息
}

type OpenacctEnterpriseNotifyRequest struct {
	OidPartner         string       `json:"oid_partner"`           //必传.商户号，ACCP系统分配给平台商户的唯一编号。
	UserId             string       `json:"user_id"`               //必传.用户在商户系统中的唯一编号，要求该编号在商户系统能唯一标识用户。由商户自定义。
	TxnSeqno           string       `json:"txn_seqno"`             //必传.商户系统唯一交易流水号。由商户自定义。
	AccpTxno           string       `json:"accp_txno"`             //必传.ACCP系统交易单号。
	OidUserno          string       `json:"oid_userno"`            //必传.ACCP系统用户编号。用户注册成功后ACCP系统返回的用户编号。
	UserStatus         string       `json:"user_status"`           //必传.用户状态。
	BankOpenFlag       string       `json:"bank_open_flag"`        //必传.银行开户标志。
	LinkedAgrtno       string       `json:"linked_agrtno"`         //绑卡协议号
	Remark             string       `json:"remark"`                //必传.备注。开户失败时，该字段内容是失败原因。
	BankAccount        string       `json:"bank_account"`          //合作银行账号。ACCP合作银行账户
	ContractSignUrl    string       `json:"contract_sign_url"`     //签约链接
	OpenAccountWillUrl string       `json:"open_account_will_url"` //开户意愿链接
	WillVerifyStatus   string       `json:"will_verify_status"`    //开户意愿状态
	WillFailResult     string       `json:"will_fail_result"`      //开户意愿失败原因
	TradeType          string       `json:"trade_type"`            //申请开户意愿业务类型
	AccountInfo        NAccountInfo `json:"account_info"`          //账户等级信息
}

type RemittanceValidInfo struct {
	PayeeAcctno   string `json:"payee_acctno"`   // 收款方银行账号
	PayeeName     string `json:"payee_name"`     // 收款方户名
	PayeeAmt      string `json:"payee_amt"`      // 打款金额
	PayeeBankcode string `json:"payee_bankcode"` // 收款方银行编码
	PayeeBankname string `json:"payee_bankname"` // 收款方银行名称
	PayeeDeadline int    `json:"payee_deadline"` // 收款方打款验证截止时间，单位为秒
}

type NAccountInfo struct {
	AccountType      string `json:"accountType"`      //账户属性。若该字段未上传，默认账户类型为账簿。账簿不能余额消费、代发。
	AccountLevel     string `json:"accountLevel"`     //账户等级。开户成功后返回的支付账户等级。
	AccountNeedType  string `json:"accountNeedType"`  //需求属性。商户申请的账户属性，与account_type可能不一致。
	AccountNeedLevel string `json:"accountNeedLevel"` //需求等级。商户申请的账户等级，与account_level可能不一致。
}

// OfflineAddFundNotificationRequest 结构体用于解析连连支付线下加款成功通知的数据。
// 该结构体包含了通知中所涉及的各项交易信息，商户可通过解析该结构体来处理加款业务逻辑。
type OfflineAddFundNotificationRequest struct {
	OidPartner    string `json:"oid_partner"`    // 商户号，由连连支付的 ACCP 系统分配给平台商户的唯一编号，用于识别商户身份。
	AccpTxno      string `json:"accp_txno"`      // ACCP 系统加款单号，同一笔线下加款的多次通知中该单号保持不变，商户需依据此单号进行幂等性控制。
	ChnlTxno      string `json:"chnl_txno"`      // 渠道交易单号，通常为网银明细流水号，用于唯一标识该笔交易在渠道中的记录。
	ChnlTime      string `json:"chnl_time"`      // 渠道交易时间，格式为 yyyyMMddHHmmss，精确到秒，记录交易发生的时间。
	Amount        string `json:"amount"`         // 交易金额，单位为元，保留两位小数，明确本次加款的金额数量。
	PayerAcctno   string `json:"payer_acctno"`   // 付款方账号，代表进行付款操作的账户编号。
	PayerAcctname string `json:"payer_acctname"` // 付款方账户名，即付款账户的所有者名称。
	OthBankName   string `json:"oth_bank_name"`  // 付款方开户行名称，可选参数，若有则提供付款方账户所在银行的名称。
	Virtualno     string `json:"virtualno"`      // 付款方虚拟卡号，在虚拟卡加款模式下返回，用于标识付款的虚拟卡。
	Virtualname   string `json:"virtualname"`    // 来账虚拟卡户名，可选参数，代表虚拟卡所属用户的名称。
	PayeeId       string `json:"payee_id"`       // 收款方标识，若收款方为用户，则为用户的 user_id；若收款方为平台商户，则为平台商户号。
	PayeeAccttype string `json:"payee_accttype"` // 收款方账户类型，可选参数，可能的取值包括用户自有可用账户（USEROWN_AVAILABLE）、平台商户自有可用账户（MCHOWN_AVAILABLE）、平台商户优惠券可用账户（MCHCOUPON_AVAILABLE）、平台商户手续费可用账户（MCHFEE_AVAILABLE）等。
	PayeeAcctno   string `json:"payee_acctno"`   // 收款方银行账号，用于接收加款的账户编号。
	PayeeAcctname string `json:"payee_acctname"` // 收款方的平台名称，即收款方在平台上的名称。
	Postscript    string `json:"postscript"`     // 交易附言，可选参数，长度不超过 255 字符，用于提供关于交易的额外说明。
}

// PaymentAsyncNotification 支付结果异步通知请求参数结构体
type PaymentAsyncNotificationRequest struct {
	OidPartner     string             `json:"oid_partner"`      // 商户号，ACCP系统分配给平台商户的唯一编号
	TxnType        string             `json:"txn_type"`         // 交易类型，如用户充值：USER_TOPUP；商户充值：MCH_TOPUP等
	AccountingDate string             `json:"accounting_date"`  // 账务日期，ACCP系统交易账务日期，交易成功时返回，格式为yyyyMMdd
	FinishTime     string             `json:"finish_time"`      // 支付完成时间，格式：yyyyMMddHHmmss
	AccpTxno       string             `json:"accp_txno"`        // ACCP系统交易单号
	ChnlTxno       string             `json:"chnl_txno"`        // 渠道交易单号，可选参数
	TxnStatus      string             `json:"txn_status"`       // 支付交易状态，如TRADE_SUCCESS:交易成功
	Bankcode       string             `json:"bankcode"`         // 银行编码，可能返回
	LinkedAgrtno   string             `json:"linked_agrtno"`    // 银行卡首次支付成功返回的绑卡协议号
	PayChnlTxno    string             `json:"pay_chnl_txno"`    // 配置后返回的渠道流水号，如微信支付单号
	SubChnlNo      string             `json:"sub_chnl_no"`      // 配置后返回的渠道商家订单号，如微信商家订单号
	B2BStoreStatus string             `json:"b2b_store_status"` // 门店认证状态，仅微信B2B支付场景下会返回，其他支付方式不返回，取值为AUTH_PASS - 已认证；NO_AUTH - 未认证
	PayChannel     string             `json:"pay_channel"`      // 交易渠道，仅微信B2B和微企付支付场景下会返回，其他支付方式不返回，如WECHAT - 微信B2b；BANK - 微企付
	ChannelData    string             `json:"channel_data"`     // 渠道扩展字段，json格式，需要特配异步通知返回格式，不同支付渠道返回不同参数
	OrderInfo      PaymentOrderInfo   `json:"orderInfo"`        // 商户订单信息
	PayerInfo      []PaymentPayerInfo `json:"payerInfo"`        // 付款方信息，组合支付场景返回付款方信息数组
	PayeeInfo      []PaymentPayeeInfo `json:"payeeInfo"`        // 收款方信息，交易分账场景返回收款方信息数组
}

// PaymentOrderInfo 商户订单信息结构体
type PaymentOrderInfo struct {
	TxnSeqno    string `json:"txn_seqno"`    // 商户系统唯一交易流水号，由商户自定义
	TxnTime     string `json:"txn_time"`     // 商户系统交易时间，格式：yyyyMMddHHmmss
	TotalAmount string `json:"total_amount"` // 订单总金额，单位为元，精确到小数点后两位
	OrderInfo   string `json:"order_info"`   // 订单信息，原样返回创单时传的订单信息，可选参数
}

// PaymentPayerInfo 付款方信息结构体
type PaymentPayerInfo struct {
	PayerType   string `json:"payer_type"`    // 付款方类型，取值为用户：USER；平台商户：MERCHANT
	PayerID     string `json:"payer_id"`      // 付款方标识，付款方为用户时设置user_id，付款方为商户时设置平台商户号
	Method      string `json:"method"`        // 付款方式，详见付款方式列表
	Amount      string `json:"amount"`        // 付款金额，付款方式对应的金额，单位为元，精确到小数点后两位，所有付款方式金额相加必须和订单总金额一致
	Acctno      string `json:"acctno"`        // 付款银行账号，付款方式为银行卡支付和企业网银B2B支付方式时返回，脱敏返回：卡号前六后四
	Acctname    string `json:"acctname"`      // 付款银行户名，付款方式为银行卡支付和企业网银B2B支付方式时返回
	ChnlPayerID string `json:"chnl_payer_id"` // 渠道付款方标识
}

// PaymentPayeeInfo 收款方信息结构体
type PaymentPayeeInfo struct {
	PayeeType string `json:"payee_type"` // 收款方类型，取值为用户：USER；平台商户：MERCHANT
	PayeeID   string `json:"payee_id"`   // 收款方标识，收款方为用户时，为用户user_id，收款方为平台商户时，取平台商户号
	Amount    string `json:"amount"`     // 收款金额，单位为元，精确到小数点后两位
}
