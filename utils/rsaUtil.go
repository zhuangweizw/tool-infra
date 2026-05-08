package utils

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
)
//rsa公钥加密
func RsaPublicEncrypt(publicKeyStr string, str string) (encodeStr string,err error) {
	key, _ := base64.StdEncoding.DecodeString(publicKeyStr)
	publicKey, err := x509.ParsePKIXPublicKey(key)
	if err != nil {
		return
	}
	pub := publicKey.(*rsa.PublicKey)
	data := []byte(str)
	re, _ := rsa.EncryptPKCS1v15(rand.Reader, pub, data) //RSA算法加密
	encodeStr = base64.StdEncoding.EncodeToString(re)
	return
}
