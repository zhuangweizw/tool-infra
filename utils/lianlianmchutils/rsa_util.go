package lianlianmchutils

import (
	"crypto"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"io/ioutil"
)

// loadPKCS1PrivateKeyFromFile 从指定文件中加载PKCS#1格式的RSA私钥
//
// 参数：
//
//	filePath - 私钥文件的路径
//
// 返回值：
//
//	*rsa.PrivateKey - 解析后的RSA私钥
//	error - 如果发生错误，则返回错误信息
func loadPKCS1PrivateKeyFromFile(filePath string) (*rsa.PrivateKey, error) {
	privateKeyData, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(privateKeyData)
	if block == nil {
		return nil, fmt.Errorf("无法解析PEM格式私钥")
	}
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return privateKey, nil
}

// loadPKCS1PublicKeyFromFile 从指定文件中加载PKCS#1格式的RSA公钥
//
// 参数：
//
//	filePath - 公钥文件的路径
//
// 返回值：
//
//	*rsa.PublicKey - 解析后的RSA公钥
//	error - 如果发生错误，则返回错误信息
//
// 说明：
//
//	该函数首先尝试从指定的文件路径中读取公钥数据。如果读取失败，会打印错误信息并返回错误。
//	接着，使用pem.Decode函数解析读取到的公钥数据。如果解析失败，会打印错误信息并返回错误。
//	最后，使用x509.ParsePKIXPublicKey函数解析公钥数据，并将其转换为*rsa.PublicKey类型返回。
func loadPKCS1PublicKeyFromFile(filePath string) (*rsa.PublicKey, error) {
	publicKeyBytes, err := ioutil.ReadFile(filePath)
	if err != nil {
		fmt.Println("[验签处理中]：验签公钥错误，请核实！")
		return nil, err
	}
	// 解析公钥
	block, _ := pem.Decode(publicKeyBytes)
	if block == nil {
		fmt.Println("[验签处理中]：公钥解析错误，请核实！")
		return nil, err
	}
	pubInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	publicKey := pubInterface.(*rsa.PublicKey)
	return publicKey, nil
}

// loadMerchantPublicKey 从缓存中加载商户的公钥。
//
// 如果缓存中没有公钥，将输出错误信息并返回错误。
//
// 参数:
// 无
//
// 返回值:
// *rsa.PublicKey: 加载的公钥。
// error: 如果加载公钥过程中发生错误，将返回错误信息。
func loadMerchantPublicKey() (*rsa.PublicKey, error) {
	publicKeyBytes := Sdk.MerchantPublicKey
	if publicKeyBytes == nil {
		fmt.Println("[验签处理中]：验签公钥错误，请核实！")
		return nil, fmt.Errorf("加载公钥失败")
	}
	// 解析公钥
	block, _ := pem.Decode(publicKeyBytes)
	if block == nil {
		fmt.Println("[验签处理中]：公钥解析错误，请核实！")
		return nil, fmt.Errorf("解析公钥失败")
	}
	pubInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	publicKey := pubInterface.(*rsa.PublicKey)
	return publicKey, nil
}

// loadMerchantPrivateKey 从缓存中加载商户的私钥。
//
// 如果缓存中没有私钥，将输出错误信息并返回错误。
//
// 参数:
// 无
//
// 返回值:
// *rsa.PrivateKey: 加载的私钥。
// error: 如果加载私钥过程中发生错误，将返回错误信息。
func loadMerchantPrivateKey(env string) (*rsa.PrivateKey, error) {
	privateKeyData := Sdk.MerchantPrivateKey
	if privateKeyData == nil {
		fmt.Println("[验签处理中]：验签公钥错误，请核实！")
		return nil, fmt.Errorf("加载公钥失败")
	}
	block, _ := pem.Decode(privateKeyData)
	if block == nil {
		return nil, fmt.Errorf("无法解析PEM格式私钥")
	}
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return privateKey, nil
}

// loadLianPublicKey 函数用于从缓存中加载并返回一个 RSA 公钥。
//
// 首先，该函数调用 encryptioncache.GetCacheMerchantPublic(false) 从缓存中获取公钥字节切片。
// 如果获取的公钥字节切片为空，则输出错误信息并返回一个错误。
//
// 接下来，使用 pem.Decode 函数尝试解码公钥字节切片。
// 如果解码失败（即 block 为 nil），则输出错误信息并返回一个错误。
//
// 然后，使用 x509.ParsePKIXPublicKey 函数尝试解析解码后的公钥数据。
// 如果解析失败，则返回相应的错误。
//
// 最后，将解析得到的公钥接口转换为 *rsa.PublicKey 类型，并返回该公钥和 nil 错误。
func loadLianPublicKey(env string) (*rsa.PublicKey, error) {
	publicKeyBytes := Sdk.LianPublicKey
	if publicKeyBytes == nil {
		fmt.Println("[验签处理中]：验签公钥错误，请核实！")
		return nil, fmt.Errorf("加载公钥失败")
	}
	// 解析公钥
	block, _ := pem.Decode(publicKeyBytes)
	if block == nil {
		fmt.Println("[验签处理中]：公钥解析错误，请核实！")
		return nil, fmt.Errorf("解析公钥失败")
	}
	pubInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	publicKey := pubInterface.(*rsa.PublicKey)
	return publicKey, nil
}

// signWithPrivateKey 使用私钥对数据进行签名
//
// 参数：
//
//	privateKey - *rsa.PrivateKey 类型的私钥
//	data - 待签名的字符串数据
//
// 返回值：
//
//	[]byte - 签名后的字节数组
//	error - 如果签名过程中发生错误，则返回错误信息；否则返回 nil
//
// 说明：
//
//	该函数首先使用 MD5 算法对输入的数据进行哈希处理，然后使用私钥对哈希值进行签名。
//	签名算法采用 PKCS#1 v1.5 填充方案。如果签名过程中出现错误，将返回相应的错误信息；否则返回签名后的字节数组。
func signWithPrivateKey(privateKey *rsa.PrivateKey, data string) ([]byte, error) {
	hash := md5.Sum([]byte(data))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.MD5, hash[:])
	if err != nil {
		return nil, err
	}
	return signature, nil
}

// Sign 使用私钥对数据进行签名（先MD5再RSA签名）
// Sign 函数用于对输入的数据进行签名
//
// 参数：
//
//	data - 待签名的字符串数据
//
// 返回值：
//
//	string - 签名后的字符串，使用Base64编码
//	error - 如果签名过程中发生错误，则返回错误信息；否则返回 nil
//
// 说明：
//
//	如果输入的数据为空，则打印错误信息并返回一个错误。
//	然后，函数会尝试从指定的文件中加载私钥。如果加载私钥失败，会打印错误信息并返回错误。
//	接着，函数会对输入的数据进行MD5哈希处理，并打印出原始数据和对应的MD5值。
//	之后，使用私钥对MD5哈希值进行签名。如果签名过程中出现错误，会打印错误信息并返回错误。
//	最后，将签名结果使用Base64编码，并打印出编码后的签名值。
//	如果整个签名过程成功完成，则返回编码后的签名值；否则返回相应的错误信息。
func Sign(env, data string) (string, error) {
	if data == "" {
		fmt.Println("[加签处理中]：待加签数据为空，请核实！")
		return "", fmt.Errorf("data is empty")
	}

	// 读取私钥内容
	privateKey, err := loadMerchantPrivateKey(env)
	if err != nil {
		fmt.Println("加载私钥出错:", err.Error())
		return "", fmt.Errorf("加载私钥失败:%s", err.Error())
	}
	// 对数据进行MD5处理
	hashed := md5.Sum([]byte(data))
	md5String := hex.EncodeToString(hashed[:])
	fmt.Println("[加签处理中]：待签名源内容对应MD5值为：", md5String)
	signature, err := signWithPrivateKey(privateKey, md5String)

	if err != nil {
		fmt.Println("[加签处理中]：签名发生错误，请核实！")
		return "", fmt.Errorf("签名失败:%s", err.Error())
	}

	result := base64.StdEncoding.EncodeToString(signature)
	fmt.Println("[加签处理中]，签名值为：", result)
	return result, nil
}

// VerifySign 使用公钥验证签名
func VerifySign(env, data string, signature string) int {
	if data == "" || signature == "" {
		fmt.Println("[验签处理中]：待验签数据或签名值为空，请核实！")
		return -1
	}
	// 读取公钥内容
	publicKey, err := loadMerchantPublicKey()
	if err != nil {
		fmt.Println("[验签处理中]：公钥解析错误，请核实！")
		return -1
	}
	// 对数据进行MD5处理
	hashed := md5.Sum([]byte(data))
	md5String := hex.EncodeToString(hashed[:])
	hash := md5.Sum([]byte(md5String))
	fmt.Println("[验签处理中]：待验签数据为：", data)
	fmt.Println("[验签处理中]：待验签数据对应MD5值为：", hash[:])
	fmt.Println("[验签处理中]：待验签名值为：", signature)

	// 解码签名
	decodedSignature, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		fmt.Println("[验签处理中]：签名解码错误，请核实！")
		return -1
	}
	// 进行验签
	err = rsa.VerifyPKCS1v15(publicKey, crypto.MD5, hash[:], decodedSignature)
	if err != nil {
		fmt.Println("[验签处理中]：验签完成，验签结果为：错误")
		return 0
	}
	fmt.Println("[验签处理中]：验签完成，验签结果为：正确")
	return 1
}

func PublicEncrypt(env string, dataStr string) string {
	data := []byte(dataStr)
	publicKey, err := loadLianPublicKey(env)
	if err != nil {
		fmt.Println("[加密处理中]：连连公钥解析错误，请核实！")
		return ""
	}
	// 计算分块大小（2048位密钥对应256字节块大小，减11字节填充）
	chunkSize := publicKey.Size() - 11
	if chunkSize <= 0 {
		return ""
	}

	var encryptedBytes []byte

	// 分块加密
	for i := 0; i < len(data); i += chunkSize {
		end := i + chunkSize
		if end > len(data) {
			end = len(data)
		}

		chunk := data[i:end]
		encryptedChunk, err := rsa.EncryptPKCS1v15(rand.Reader, publicKey, chunk)
		if err != nil {
			return ""
		}
		encryptedBytes = append(encryptedBytes, encryptedChunk...)
	}

	// Base64编码
	return base64.StdEncoding.EncodeToString(encryptedBytes)
}
