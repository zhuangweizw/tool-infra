//加密解密工具类
package utils

import (
	"crypto/md5"
	"fmt"
	"io"
	"math/rand"
)

func Md5V(str string) string  {
	w := md5.New()
	io.WriteString(w, str)
	md5str := fmt.Sprintf("%x", w.Sum(nil))
	return md5str
}

func RandomSmsVerify(n int) string{
	var letters = []rune("0123456789")
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func RandomSmsVerifyAll(n int) string{
	var letters = []rune("0123456789abcdefghijklmnopqrstuvwxyz")
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

