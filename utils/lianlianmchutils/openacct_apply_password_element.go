package lianlianmchutils

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"time"
)

// 个人用户开户申请请求结构体
type ReqOpenacctApplyPasswordElement struct {
	Timestamp        string  `json:"timestamp"`
	OidPartner       string  `json:"oid_partner"`
	PartnerName      string  `json:"partner_name"`      //商户名称，余额支付场景必填。
	UserId           string  `json:"user_id"`           //用户在商户系统中的唯一标识，修改密码、换绑卡、支付密码场景必填。
	TxnSeqno         string  `json:"txn_seqno"`         //商户系统唯一交易流水号，由商户自定义，余额支付场景时必填。
	Amount           float64 `json:"amount"`            //交易金额，单位：元，精确到小数点后两位
	PasswordScene    string  `json:"password_scene"`    // 密码使用场景
	EncryptAlgorithm string  `json:"encrypt_algorithm"` //加密算法
	FlagChnl         string  `json:"flag_chnl"`         // PCH5 在PC场景下使用 H5 在H5场景
	PyeeName         string  `json:"pyee_name"`         //收款人姓名，支付和提现场景必填。
}

type RedOpenacctApplyPasswordElement struct {
	RetCode              string `json:"ret_code"`               // 返回码
	RetMsg               string `json:"ret_msg"`                // 返回消息
	OidPartner           string `json:"oid_partner"`            // 商户合作伙伴ID
	PasswordElementToken string `json:"password_element_token"` // 用于唤起密码控件的token
}

// OpenacctApplyPasswordElement 函数用于申请密码控件Token
// https://open.lianlianpay.com/docs/accp/accpstandard/apply-password-element.html
// 参数：
//
//	env: 环境标识，例如"prod"表示生产环境，"test"表示测试环境
//	oidPartner: 合作伙伴标识
//	userId: 用户ID
//	flagChnl: 渠道标识
//	txnSeqno: 事务序列号
//	passwordScene: 密码场景标识
//	pyeeName: 收款人姓名
//	amount: 交易金额
//
// 返回值：
//
//	*RedOpenacctApplyPasswordElement: 返回一个指向RedOpenacctApplyPasswordElement结构体的指针，包含申请密码控件Token的结果
//	error: 如果函数执行过程中发生错误，将返回一个非nil的错误值
func OpenacctApplyPasswordElement(env, oidPartner, userId, flagChnl, txnSeqno, passwordScene, pyeeName string, amount float64) (*RedOpenacctApplyPasswordElement, error) {
	url := GetGwUrl(env, "v1/acctmgr/apply-password-element")
	data := ReqOpenacctApplyPasswordElement{
		Timestamp:        utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		OidPartner:       oidPartner,
		UserId:           userId,
		FlagChnl:         flagChnl,
		TxnSeqno:         txnSeqno,
		PasswordScene:    passwordScene,
		PyeeName:         pyeeName,
		EncryptAlgorithm: GetEncrypt(flagChnl),
		Amount:           amount,
	}
	// 生成虚拟请求数据
	jsonData, err := json.Marshal(data)
	headers := GetHeaders(env, jsonData)
	responseData, err := SendPOSTRequest(url, headers, jsonData)
	if err != nil {
		return nil, fmt.Errorf("申请密码控件Token失败: %v", err.Error())
	}
	fmt.Println("响应:", string(responseData))
	var red RedOpenacctApplyPasswordElement
	if err := json.Unmarshal(responseData, &red); err != nil {
		return nil, fmt.Errorf("反序列化响应数据失败: %v", err.Error())
	}
	return &red, nil
}
