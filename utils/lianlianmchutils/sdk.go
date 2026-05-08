package lianlianmchutils

var Sdk = NewSDK()

type SDK struct {
	MerchantPublicKey  []byte // 商户公钥
	MerchantPrivateKey []byte // 商户私钥
	LianPublicKey      []byte // 连连公钥
}

// NewSDK 创建一个新的 SDK 实例
func NewSDK() *SDK {
	return &SDK{}
}

// Init 初始化 SDK 实例
func (s *SDK) Init(merchantPublicKey, merchantPrivateKey, lianPublicKey []byte) {
	s.MerchantPublicKey = merchantPublicKey
	s.MerchantPrivateKey = merchantPrivateKey
	s.LianPublicKey = lianPublicKey
}
