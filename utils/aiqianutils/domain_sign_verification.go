package aiqianutils

import (
	"crypto"
	"crypto/md5"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"github.com/gogap/errors"
	"net/url"
)

// 获取MD5的计算函数
func GetMd5(input string) string {
	hash := md5.New()
	hash.Write([]byte(input))
	return hex.EncodeToString(hash.Sum(nil))
}

// URL解码
func UrlDecode(input string) (string, error) {
	return url.QueryUnescape(input)
}

// RSA 签名验证
func RsaVerify(publicKeyBase64, data string, signBytes []byte) error {
	// 解码公钥
	pubKeyBytes, err := base64.StdEncoding.DecodeString(publicKeyBase64)
	if err != nil {
		return fmt.Errorf("解码公钥失败: %v", err)
	}

	// 解析公钥
	pubKey, err := x509.ParsePKIXPublicKey(pubKeyBytes)
	if err != nil {
		return fmt.Errorf("解析公钥失败: %v", err)
	}

	// 类型断言为 rsa.PublicKey
	rsaPubKey, ok := pubKey.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("公钥类型错误")
	}

	// 计算数据的 SHA1 哈希值
	hash := sha1.New()
	hash.Write([]byte(data))
	hashed := hash.Sum(nil)

	// 验证签名
	err = rsa.VerifyPKCS1v15(rsaPubKey, crypto.SHA1, hashed, signBytes)
	if err != nil {
		return fmt.Errorf("RSA 验证失败: %v", err)
	}

	return nil
}

// 验证签名
func AiqianVerifySign(name, idCard, serialNo, sign string, result int) error {
	publicKey := publicKey
	// 计算MD5
	md5Str := GetMd5(name + idCard)

	// URL解码签名字符串
	signDecoded, err := UrlDecode(sign)
	if err != nil {
		return fmt.Errorf("失败: %v", err)
	}

	// Base64解码签名
	signBytes, err := base64.StdEncoding.DecodeString(signDecoded)
	if err != nil {
		return fmt.Errorf("失败: %v", err)
	}

	// 创建要验证的数据字符串
	signString := md5Str + serialNo + fmt.Sprintf("%d", result)

	// 验证签名
	err = RsaVerify(publicKey, signString, signBytes)
	if err != nil {
		return fmt.Errorf("失败: %v", err)
	}

	// 返回验证结果
	return nil
}

// 合同验签
func contractRsaSignCheck(sign string, jsonStr string, publicKeyBase64 string) error {
	// 1. 解码公钥
	pubKey, err := base64.StdEncoding.DecodeString(publicKeyBase64)
	if err != nil {
		return fmt.Errorf("解码公钥失败: %v", err)
	}

	// 2. 将公钥从 base64 字符串转换为 *rsa.PublicKey 类型
	pub, err := x509.ParsePKIXPublicKey(pubKey)
	if err != nil {
		return fmt.Errorf("解析公钥失败: %v", err)
	}

	rsaPubKey, ok := pub.(*rsa.PublicKey)
	if !ok {
		return errors.New("公钥解析为 RSA 类型失败")
	}

	// 3. 计算待验证数据的 SHA1 哈希
	hash := sha1.New() // 改成 SHA1
	hash.Write([]byte(jsonStr))
	hashed := hash.Sum(nil)

	// 4. 解码签名（base64 格式）
	signature, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return fmt.Errorf("解码签名失败: %v", err)
	}

	// 5. 使用公钥验证签名
	err = rsa.VerifyPKCS1v15(rsaPubKey, crypto.SHA1, hashed, signature) // 使用 SHA1
	if err != nil {
		return fmt.Errorf("签名验证失败: %v", err)
	}

	// 签名验证成功
	return nil
}

// 合同验签
func ContractVerifySign(json, sign string) error {

	err := contractRsaSignCheck(sign, json, publicKey)
	if err != nil {
		return err
	}

	return nil
}

// 某个用户签署完成（用户签署状态 signStatus=2）之后回调地址
type SignContractUserNotifyUrlRequest struct {
	Account      string `json:"account"`      // 用户唯一识别号
	Action       string `json:"action"`       // 签署动作，固定为 "signCompleted"
	ContractNo   string `json:"contractNo"`   // 合同编号
	Status       string `json:"status"`       // 合同状态
	SignTime     string `json:"signTime"`     // 签署完成时间
	Timestamp    string `json:"timestamp"`    // 签署完成时间戳
	ValidityTime string `json:"validityTime"` // 合同过期时间
	SignMark     string `json:"signMark"`     // 业务系统传递的唯一标识（自定义业务编号）
}
