package utils

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

//结果拼接
func JoinField(a interface{}, field string, sep string) string {
	t := reflect.ValueOf(a)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	switch t.Len() {
	case 0:
		return ""
	}
	n := len(sep) * (t.Len() - 1)
	for i, c := 0, t.Len(); i < c; i++ {
		val := t.Index(i)
		if val.Kind() == reflect.Ptr {
			val = val.Elem()
		}
		n += len(fmt.Sprint(val.FieldByName(field)))
	}
	var b strings.Builder
	b.Grow(n)
	val := t.Index(0)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	b.WriteString(fmt.Sprint(val.FieldByName(field)))
	for i, c := 1, t.Len(); i < c; i++ {
		val := t.Index(i)
		if val.Kind() == reflect.Ptr {
			val = val.Elem()
		}
		b.WriteString(sep)
		b.WriteString(fmt.Sprint(val.FieldByName(field)))
	}
	return b.String()
}

//字符串数组链接字符串
func JoinString(a interface{}, sep string) string {
	t := reflect.ValueOf(a)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	n := len(sep) * (t.Len() - 1)
	for i, c := 0, t.Len(); i < c; i++ {
		n += len(fmt.Sprint(t.Index(i)))
	}
	var b strings.Builder
	b.Grow(n)
	b.WriteString(fmt.Sprint(t.Index(0)))
	for i, c := 1, t.Len(); i < c; i++ {
		b.WriteString(sep)
		b.WriteString(fmt.Sprint(t.Index(i)))
	}
	return b.String()
}

//拼接数组
func JoinArrayToString(s []string, isSingle bool, sep string) string {
	l := len(s)
	if l == 0 {
		return ""
	}
	str := ""
	for i, v := range s {
		if isSingle {
			str += fmt.Sprintf("'%s'", v)
		} else {
			str += v
		}
		if i != (l - 1) {
			str += ","
		}
	}
	return str
}

//路径截取
func Substr(s string, pos, length int) string {
	runes := []rune(s)
	l := pos + length
	if l > len(runes) {
		l = len(runes)
	}
	return string(runes[pos:l])
}

//json字符串转化为map
func JsonStrToMap(jsonStr string) (m map[string]interface{}, err error) {
	m = make(map[string]interface{})
	err = json.Unmarshal([]byte(jsonStr), &m)
	return
}

//struct转化为map
func StructToMap(stuct interface{}) (m map[string]interface{}, err error) {
	m = make(map[string]interface{})
	stuctByte, _ := json.Marshal(stuct)
	err = json.Unmarshal(stuctByte, &m)
	return
}

func NumberToString(a interface{}) string {
	if v, p := a.(int); p {
		return strconv.Itoa(v)
	}
	if v, p := a.(int16); p {
		return strconv.Itoa(int(v))
	}
	if v, p := a.(int32); p {
		return strconv.Itoa(int(v))
	}
	if v, p := a.(int64); p {
		return strconv.Itoa(int(v))
	}
	if v, p := a.(uint); p {
		return strconv.Itoa(int(v))
	}
	if v, p := a.(float32); p {
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	}
	if v, p := a.(float64); p {
		return strconv.FormatFloat(v, 'f', -1, 32)
	}
	if v, p := a.(string); p { //如果传入的string,直接返回
		return v
	}
	return "change to String error"
}

func StringToFloat64(value string) float64 {
	var val float64
	if value == "" {
		return val
	}
	val, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return val
}

func StringToInt(value string) int {
	var val int
	if value == "" {
		return val
	}
	val, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return val
}

func HidePhone(phone string) string {
	re := VerifyPhone(phone)
	var newPhone string
	if re {
		newPhone = phone[:3] + "*****" + phone[7:]
	}
	return newPhone
}

func Strval(value interface{}) string {
	var key string
	if value == nil {
		return key
	}

	switch value.(type) {
	case float64:
		ft := value.(float64)
		key = strconv.FormatFloat(ft, 'f', -1, 64)
	case float32:
		ft := value.(float32)
		key = strconv.FormatFloat(float64(ft), 'f', -1, 64)
	case int:
		it := value.(int)
		key = strconv.Itoa(it)
	case uint:
		it := value.(uint)
		key = strconv.Itoa(int(it))
	case int8:
		it := value.(int8)
		key = strconv.Itoa(int(it))
	case uint8:
		it := value.(uint8)
		key = strconv.Itoa(int(it))
	case int16:
		it := value.(int16)
		key = strconv.Itoa(int(it))
	case uint16:
		it := value.(uint16)
		key = strconv.Itoa(int(it))
	case int32:
		it := value.(int32)
		key = strconv.Itoa(int(it))
	case uint32:
		it := value.(uint32)
		key = strconv.Itoa(int(it))
	case int64:
		it := value.(int64)
		key = strconv.FormatInt(it, 10)
	case uint64:
		it := value.(uint64)
		key = strconv.FormatUint(it, 10)
	case string:
		key = value.(string)
	case []byte:
		key = string(value.([]byte))
	default:
		newValue, _ := json.Marshal(value)
		key = string(newValue)
	}

	return key
}

//emoji表情解码
func UnicodeEmojiDecode(s string) string {
	//emoji表情的数据表达式
	re := regexp.MustCompile("\\[[\\\\u0-9a-zA-Z]+\\]")
	//提取emoji数据表达式
	reg := regexp.MustCompile("\\[\\\\u|]")
	src := re.FindAllString(s, -1)
	for i := 0; i < len(src); i++ {
		e := reg.ReplaceAllString(src[i], "")
		p, err := strconv.ParseInt(e, 16, 32)
		if err == nil {
			s = strings.Replace(s, src[i], string(rune(p)), -1)
		}
	}
	return s
}

//emoji表情转换
func UnicodeEmojiCode(s string) string {
	ret := ""
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		if len(string(rs[i])) == 4 {
			u := `[\u` + strconv.FormatInt(int64(rs[i]), 16) + `]`
			ret += u

		} else {
			ret += string(rs[i])
		}
	}
	return ret
}

//去掉换行符
func RemoveLBR(text string) string {
	re := regexp.MustCompile(`\x{000D}\x{000A}|[\x{000A}\x{000B}\x{000C}\x{000D}\x{0085}\x{2028}\x{2029}]`)
	return re.ReplaceAllString(text, ``)
}

//检查字符串中是否都是数字
func CheckStrAllNumber(str string) bool {
	for _, r := range str {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// 将字符串分割成指定长度的部分
func SplitStringIntoParts(s string, maxLength int) []string {
	var parts []string
	runes := []rune(s)
	for i := 0; i < len(runes); i += maxLength {
		end := i + maxLength
		if end > len(runes) {
			end = len(runes)
		}
		parts = append(parts, string(runes[i:end]))
	}
	return parts
}

// 从文本中提取所有数字并返回它们的浮点数切片
func ExtractNumbersFromText(s string) ([]float64, error) {
	// 使用正则表达式匹配整数和浮点数
	re := regexp.MustCompile(`\d+\.\d+|\.\d+|\d+`)
	matches := re.FindAllString(s, -1)

	if len(matches) == 0 {
		return nil, fmt.Errorf("未找到数字")
	}

	// 将匹配到的字符串转换为浮点数
	floats := make([]float64, len(matches))
	for i, match := range matches {
		f, err := strconv.ParseFloat(match, 64)
		if err != nil {
			return nil, fmt.Errorf("无法将 %s 转换为浮点数: %v", match, err)
		}
		floats[i] = f
	}

	return floats, nil
}