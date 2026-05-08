package liantest

import (
	"encoding/json"
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"gitlab.richmall.com.cn/tool/infra/utils"
	"gitlab.richmall.com.cn/tool/infra/utils/lianlianutils"
	"testing"
	"time"
)

func TestTransferMorepyee(t *testing.T) {
	initKey()
	Convey("内部代发", t, func() {
		//风险控制参数
		riskParams := lianlianutils.RiskItemParams{
			FrmsWareCategory:     "2027",                                             //商品类别
			UserInfoMerchtUserno: "L557540644126457857",                              //商户用户编号
			UserInfoBindPhone:    "",                                                 //用户绑定手机号
			UserInfoDtRegister:   utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS), //用户注册时间
			GoodsName:            "物流运费",                                             //商品名称
			FrmsClientChnl:       "16",                                               //业务来源。0:商户代扣模式 10:APP 13:PC 16:H5 18:IVR
			FrmsIpAddr:           "112.86.67.106",                                    //用户交易请求IP，frms_client_chnl=0可不传
			UserAuthFlag:         "1",                                                //该字段指开通API的商户，用户有无勾选连连支付服务协议。（商户接入微信扫码支付时，该字段无需传输）
			RepayAuthFlag:        "",                                                 //协议代扣场景必传，该字段指开通代扣功能的商户，用户是否有授权商户委托第三方支付扣款，且协议在有效期内
		}
		riskItemJSON, _ := json.Marshal(riskParams)
		riskItemStr := string(riskItemJSON)
		params := lianlianutils.TransferMorepyeeRequest{
			Timestamp:  utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
			OidPartner: oidPartner,
			NotifyURL:  "http://dw127.richmall.com.cn/notify/pay-notify",
			RiskItem:   riskItemStr,
		}
		params.OrderInfo = orderInfo()
		params.PayerInfo = payerInfo()
		params.PayeeInfo = payeeInfo()
		red, err := lianlianutils.TransferMorepyee(env, params)
		fmt.Println(red)
		fmt.Println(err)
	})
}

func orderInfo() lianlianutils.TransferOrderInfo {
	txnSeqno := fmt.Sprint("TF", time.Now().Unix())
	fmt.Println("TxnSeqno:", txnSeqno)
	orderInfo := lianlianutils.TransferOrderInfo{
		TxnSeqno:    txnSeqno,
		TxnTime:     utils.FormatDate(time.Now(), utils.YYYYMMDDHHMMSS),
		TotalAmount: 1,
		TxnPurpose:  "物流运费",
		OrderInfo:   "物流运输",
	}
	return orderInfo
}

func payerInfo() lianlianutils.TransferPayerInfo {
	payerInfo := lianlianutils.TransferPayerInfo{
		PayerId:   "L557540644126457857",
		PayerType: "USER",
		Password:  "pTQ000FSgGJDpk9m47JO29jn9RXruxp4tAcxMbreSfPeOVetIfLpKiBIn+JLoEpnqXvRozvd1JfaY2m0FltXBzsD147VpAYYwP6CoWjuVsbJ/3rJWvUK9gyKCn7UDbLqik6DPKi3S4JBjuz506SjS1930y4Dx4EagyXcaDCIUw2arrpCPz2gl/XYO5TGd0K5MB8wFqoUX9qdyT70SOObzi7YRdCAgc+wqc/fErXGRe3UMx3pL/casDG0C1907ohDfV6ZSLq5SI2TBmJEzv6Hpg==",
		RandomKey: "a9501535-8088-470d-a9e6-4b68ad05743f",
	}
	return payerInfo
}

func payeeInfo() []lianlianutils.TransferPayeeInfo {
	payeeInfos := []lianlianutils.TransferPayeeInfo{}
	payeeInfo := lianlianutils.TransferPayeeInfo{
		PayeeId:     "L557541010037538817",
		PayeeType:   "USER",
		PayeeAmount: "1",
	}
	payeeInfos = append(payeeInfos, payeeInfo)
	return payeeInfos
}
