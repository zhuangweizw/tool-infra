package order

import (
	"encoding/json"
	"fmt"
	"gitlab.richmall.com.cn/tool/infra/wechat/context"
	"gitlab.richmall.com.cn/tool/infra/wechat/util"
)

const (
	setMsgJumpPathURL        = "https://api.weixin.qq.com/wxa/sec/order/set_msg_jump_path"
	uploadShippingInfoURL    = "https://api.weixin.qq.com/wxa/sec/order/upload_shipping_info"
	isTradeManagedURL        = "https://api.weixin.qq.com/wxa/sec/order/is_trade_managed"
	updateOrderDetailPathURL = "https://api.weixin.qq.com/wxa/sec/order/update_order_detail_path"
)

type Shipping struct {
	*context.Context
}

func NewShipping(context *context.Context) *Shipping {
	shipping := new(Shipping)
	shipping.Context = context
	return shipping
}

// 发货信息同步小程序平台
// 发货方式，1快递 2自提 3同城配送
type OrderKey struct {
	OrderNumberType int    `json:"order_number_type"` //订单单号类型，用于确认需要上传详情的订单。枚举值1，使用下单商户号和商户侧单号；枚举值2，使用微信支付单号。
	TransactionId   string `json:"transaction_id"`    //原支付交易对应的微信订单号
}
type Contact struct {
	ConsignorContact string `json:"consignor_contact"` //寄件人联系方式，寄件人联系方式，采用掩码传输，最后4位数字不能打掩码 示例值: `189****1234, 021-****1234, ****1234, 0**2-***1234, 0**2-******23-10, ****123-8008` 值限制: 0 ≤ value ≤ 1024
	ReceiverContact  string `json:"receiver_contact"`  //收件人联系方式，收件人联系方式为，采用掩码传输，最后4位数字不能打掩码 示例值: `189****1234, 021-****1234, ****1234, 0**2-***1234, 0**2-******23-10, ****123-8008` 值限制: 0 ≤ value ≤ 1024
}
type ShippingInfo struct {
	TrackingNo     string   `json:"tracking_no"`     //物流单号，物流快递发货时必填，示例值: 323244567777 字符字节限制: [1, 128]
	ExpressCompany string   `json:"express_company"` //物流公司编码，快递公司ID，参见「查询物流公司编码列表」，物流快递发货时必填， 示例值: DHL 字符字节限制: [1, 128]
	ItemDesc       string   `json:"item_desc"`       //商品信息，例如：微信红包抱枕*1个，限120个字以内
	Contact        *Contact `json:"contact"`         //联系方式，当发货的物流公司为顺丰时，联系方式为必填，收件人或寄件人联系方式二选一
}
type Payer struct {
	Openid string `json:"openid"` //用户标识，用户在小程序appid下的唯一标识
}
type ExpressInfo struct {
	OrderKey      *OrderKey       `json:"order_key"`
	LogisticsType int             `json:"logistics_type"` //物流模式，发货方式枚举值：1、实体物流配送采用快递公司进行实体物流配送形式 2、同城配送 3、虚拟商品，虚拟商品，例如话费充值，点卡等，无实体配送形式 4、用户自提
	DeliveryMode  int             `json:"delivery_mode"`  //发货模式，发货模式枚举值：1、UNIFIED_DELIVERY（统一发货）2、SPLIT_DELIVERY（分拆发货） 示例值: UNIFIED_DELIVERY
	ShippingList  []*ShippingInfo `json:"shipping_list"`  //物流信息列表，发货物流单列表，支持统一发货（单个物流单）和分拆发货（多个物流单）两种模式，多重性: [1, 10]
	UploadTime    string          `json:"upload_time"`    //上传时间，用于标识请求的先后顺序 示例值: `2022-12-15T13:29:35.120+08:00`
	Payer         *Payer          `json:"payer"`          //支付者，支付者信息
}

type ResShippingInfo struct {
	util.CommonError
}

type JumpPath struct {
	Path string `json:"path"`
}

type TradeManage struct {
	Appid string `json:"appid"`
}

type ResTradeManage struct {
	util.CommonError
	IsTradeManaged bool `json:"is_trade_managed"`
}

type UpdateOrderDetailPathDTO struct {
	Path string `json:"path"`
}

type ResUpdateOrderDetailPath struct {
	util.CommonError
}

func (shipping *Shipping) UploadShippingInfo(info *ExpressInfo, orderId, memberId string) error {
	//获取access_token
	accessToken, err := shipping.GetAccessToken()
	if err != nil {
		return err
	}
	//拼接请求地址
	postUrl := fmt.Sprintf("%s?access_token=%s", setMsgJumpPathURL, accessToken)
	res := ResShippingInfo{}
	//设置跳转路径
	path := "pages/order/receive?id=" + orderId + "&userId=" + memberId
	util.PostJSON(postUrl, &JumpPath{
		Path: path,
	})
	//发货状态录入
	postUrl = fmt.Sprintf("%s?access_token=%s", uploadShippingInfoURL, accessToken)
	resByte, err := util.PostJSON(postUrl, info)
	if err != nil {
		return err
	}
	err = json.Unmarshal(resByte, &res)
	if err != nil {
		return err
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf(res.ErrMsg)
	}

	return err
}

func (shipping *Shipping) IsTradeManaged(appid string) (bool, error) {
	//获取access_token
	accessToken, err := shipping.GetAccessToken()
	if err != nil {
		return false, err
	}
	postUrl := fmt.Sprintf("%s?access_token=%s", isTradeManagedURL, accessToken)
	resByte, err := util.PostJSON(postUrl, &TradeManage{
		Appid: appid,
	})
	if err != nil {
		return false, err
	}
	res := ResTradeManage{}
	err = json.Unmarshal(resByte, &res)
	if err != nil {
		return false, err
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf(res.ErrMsg)
	}

	return res.IsTradeManaged, err
}

// 配置订单详情路径
func (shipping *Shipping) UpdateOrderDetailPath() (bool, error) {
	//获取access_token
	accessToken, err := shipping.GetAccessToken()
	if err != nil {
		return false, err
	}
	postUrl := fmt.Sprintf("%s?access_token=%s", updateOrderDetailPathURL, accessToken)
	resByte, err := util.PostJSON(postUrl, &UpdateOrderDetailPathDTO{
		Path: "pages/order/receive?out_trade_no=${商品订单号}",
	})
	if err != nil {
		return false, err
	}
	res := ResUpdateOrderDetailPath{}
	err = json.Unmarshal(resByte, &res)
	if err != nil {
		return false, err
	}
	if res.ErrCode != 0 {
		err = fmt.Errorf(res.ErrMsg)
		return false, err
	}

	return true, nil
}
