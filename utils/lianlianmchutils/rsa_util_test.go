package lianlianmchutils

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"testing"
)

func TestLoadMerchantPrivateKey(t *testing.T) {
	Convey("加载私钥", t, func() {
		env := "test"
		//privateKeyStr := `MIICdwIBADANBgkqhkiG9w0BAQEFAASCAmEwggJdAgEAAoGBAOilN4tR7HpNYvSBra/DzebemoAiGtGeaxa+qebx/O2YAdUFPI+xTKTX2ETyqSzGfbxXpmSax7tXOdoa3uyaFnhKRGRvLdq1kTSTu7q5s6gTryxVH2m62Py8Pw0sKcuuV0CxtxkrxUzGQN+QSxf+TyNAv5rYi/ayvsDgWdB3cRqbAgMBAAECgYEAj02d/jqTcO6UQspSY484GLsL7luTq4Vqr5L4cyKiSvQ0RLQ6DsUG0g+Gz0muPb9ymf5fp17UIyjioN+ma5WquncHGm6ElIuRv2jYbGOnl9q2cMyNsAZCiSWfR++op+6UZbzpoNDiYzeKbNUz6L1fJjzCt52w/RbkDncJd2mVDRkCQQD/Uz3QnrWfCeWmBbsAZVoM57n01k7hyLWmDMYoKh8vnzKjrWScDkaQ6qGTbPVL3x0EBoxgb/smnT6/A5XyB9bvAkEA6UKhP1KLi/ImaLFUgLvEvmbUrpzY2I1+jgdsoj9Bm4a8K+KROsnNAIvRsKNgJPWd64uuQntUFPKkcyfBV1MXFQJBAJGs3Mf6xYVIEE75VgiTyx0x2VdoLvmDmqBzCVxBLCnvmuToOU8QlhJ4zFdhA1OWqOdzFQSw34rYjMRPN24wKuECQEqpYhVzpWkA9BxUjli6QUo0feT6HUqLV7O8WqBAIQ7X/IkLdzLa/vwqxM6GLLMHzylixz9OXGZsGAkn83GxDdUCQA9+pQOitY0WranUHeZFKWAHZszSjtbe6wDAdiKdXCfig0/rOdxAODCbQrQs7PYy1ed8DuVQlHPwRGtokVGHATU`
		privateKeyStr := `-----BEGIN RSA PRIVATE KEY-----
MIICXQIBAAKBgQDopTeLUex6TWL0ga2vw83m3pqAIhrRnmsWvqnm8fztmAHVBTyP
sUyk19hE8qksxn28V6Zkmse7VznaGt7smhZ4SkRkby3atZE0k7u6ubOoE68sVR9p
utj8vD8NLCnLrldAsbcZK8VMxkDfkEsX/k8jQL+a2Iv2sr7A4FnQd3EamwIDAQAB
AoGBAI9Nnf46k3DulELKUmOPOBi7C+5bk6uFaq+S+HMiokr0NES0Og7FBtIPhs9J
rj2/cpn+X6de1CMo4qDfpmuVqrp3BxpuhJSLkb9o2Gxjp5fatnDMjbAGQokln0fv
qKfulGW86aDQ4mM3imzVM+i9XyY8wredsP0W5A53CXdplQ0ZAkEA/1M90J61nwnl
pgW7AGVaDOe59NZO4ci1pgzGKCofL58yo61knA5GkOqhk2z1S98dBAaMYG/7Jp0+
vwOV8gfW7wJBAOlCoT9Si4vyJmixVIC7xL5m1K6c2NiNfo4HbKI/QZuGvCvikTrJ
zQCL0bCjYCT1neuLrkJ7VBTypHMnwVdTFxUCQQCRrNzH+sWFSBBO+VYIk8sdMdlX
aC75g5qgcwlcQSwp75rk6DlPEJYSeMxXYQNTlqjncxUEsN+K2IzETzduMCrhAkBK
qWIVc6VpAPQcVI5YukFKNH3k+h1Ki1ezvFqgQCEO1/yJC3cy2v78KsTOhiyzB88p
Ysc/TlxmbBgJJ/NxsQ3VAkAPfqUDorWNFq2p1B3mRSlgB2bM0o7W3usAwHYinVwn
4oNP6zncQDgwm0K0LOz2MtXnfA7lUJRz8ERraJFRhwE1
-----END RSA PRIVATE KEY-----`
		privateKeyData := []byte(privateKeyStr)
		Sdk.Init(nil, privateKeyData, nil)
		// 读取私钥内容
		privateKey, err := loadMerchantPrivateKey(env)
		if err != nil {
			fmt.Println("读取私钥失败")
		} else {
			fmt.Println("加载私钥成功")
		}
		fmt.Println(privateKey)
	})
}

func TestPublicEncrypt(t *testing.T) {
	Convey("公钥加签名", t, func() {
		env := "test"
		//privateKeyStr := `MIICdwIBADANBgkqhkiG9w0BAQEFAASCAmEwggJdAgEAAoGBAOilN4tR7HpNYvSBra/DzebemoAiGtGeaxa+qebx/O2YAdUFPI+xTKTX2ETyqSzGfbxXpmSax7tXOdoa3uyaFnhKRGRvLdq1kTSTu7q5s6gTryxVH2m62Py8Pw0sKcuuV0CxtxkrxUzGQN+QSxf+TyNAv5rYi/ayvsDgWdB3cRqbAgMBAAECgYEAj02d/jqTcO6UQspSY484GLsL7luTq4Vqr5L4cyKiSvQ0RLQ6DsUG0g+Gz0muPb9ymf5fp17UIyjioN+ma5WquncHGm6ElIuRv2jYbGOnl9q2cMyNsAZCiSWfR++op+6UZbzpoNDiYzeKbNUz6L1fJjzCt52w/RbkDncJd2mVDRkCQQD/Uz3QnrWfCeWmBbsAZVoM57n01k7hyLWmDMYoKh8vnzKjrWScDkaQ6qGTbPVL3x0EBoxgb/smnT6/A5XyB9bvAkEA6UKhP1KLi/ImaLFUgLvEvmbUrpzY2I1+jgdsoj9Bm4a8K+KROsnNAIvRsKNgJPWd64uuQntUFPKkcyfBV1MXFQJBAJGs3Mf6xYVIEE75VgiTyx0x2VdoLvmDmqBzCVxBLCnvmuToOU8QlhJ4zFdhA1OWqOdzFQSw34rYjMRPN24wKuECQEqpYhVzpWkA9BxUjli6QUo0feT6HUqLV7O8WqBAIQ7X/IkLdzLa/vwqxM6GLLMHzylixz9OXGZsGAkn83GxDdUCQA9+pQOitY0WranUHeZFKWAHZszSjtbe6wDAdiKdXCfig0/rOdxAODCbQrQs7PYy1ed8DuVQlHPwRGtokVGHATU`
		publicKeyStr := `-----BEGIN PUBLIC KEY-----
MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQCSS/DiwdCf/aZsxxcacDnooGph3d2JOj5GXWi+
q3gznZauZjkNP8SKl3J2liP0O6rU/Y/29+IUe+GTMhMOFJuZm1htAtKiu5ekW0GlBMWxf4FPkYlQ
kPE0FtaoMP3gYfh+OwI+fIRrpW3ySn3mScnc6Z700nU/VYrRkfcSCbSnRwIDAQAB
-----END PUBLIC KEY-----`
		publicKeyData := []byte(publicKeyStr)
		Sdk.Init(nil, nil, publicKeyData)
		// 读取私钥内容
		re := PublicEncrypt(env, "862527141@qq.com")
		fmt.Println("email:", re)
		re = PublicEncrypt(env, "蒋子豪")
		fmt.Println("name:", re)
		re = PublicEncrypt(env, "17712689482")
		fmt.Println("phone:", re)
	})
}
