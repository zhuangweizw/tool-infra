package base

import (
	"github.com/gogap/errors"
	"github.com/kataras/iris/v12"
	"gitlab.richmall.com.cn/tool/infra/common"
)

type ResCode int

const (
	ResCodeOk              ResCode = 1000
	ResCodeError           ResCode = 2000
	ResCodeTokenParseError ResCode = 2002 // 补充缺失的错误码

	OptionSuccess              string = "Success"
	OptionError                string = "Operation failed"
	TokenParseFailurAndInvalid string = "Token parse failed: invalid token"
	TokenParseFailur           string = "Token parse failed"
	TokenExactFailur           string = "Token extract failed"
	TokenParseFailurAndEmpty   string = "Token parse failed: empty token"
	TokenExpire                string = "Token expired"
)

var resErrorARR = map[ResCode]string{
	1000: "操作成功",
	2000: "操作失败",
}
var resErrorHKARR = map[ResCode]string{
	1000: "操作成功",
	2000: "操作失敗",
}

var (
	ERR_OPTION_FAILED = errors.TN("", 2000, "操作失败")
)

type Code struct {
	Val int
	Msg string
}

type Res struct {
	Code    ResCode     `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}
type ResList struct {
	List      interface{} `json:"list"`
	PageInfo  interface{} `json:"pageInfo"`
	OtherData interface{} `json:"other_data"`
}

func Ok(ctx iris.Context, msg string, data interface{}) {
	if msg == "" {
		msg = OptionSuccess
	}
	res := Res{
		Code:    ResCodeOk,
		Message: msg,
		Data:    data,
	}
	ctx.JSON(res)
}

// common error define
func Error(ctx iris.Context, code ResCode, msg string, data interface{}) {

	if msg == "" {
		msg = OptionError
	}
	res := Res{
		Code:    code,
		Message: msg,
		Data:    data,
	}
	ctx.JSON(res)
}

func Return(ctx iris.Context, code ResCode, msg string, data interface{}) {
	if msg == "" {
		lang := GetLang(ctx)
		msg = getErrorValue(code, lang)
	}
	if code >= 2000 { //1000，2000之间为正确返回值
		Error(ctx, code, msg, data)
		return
	}
	Ok(ctx, msg, data)
}
func ReturnOk(msg string, data interface{}) Res {
	res := Res{
		Code:    ResCodeOk,
		Message: OptionSuccess,
		Data:    data,
	}
	if msg != "" {
		res.Message = msg
	}
	return res
}

func getErrorValue(code ResCode, lang string) string {
	msg := ""
	if lang == common.LangHK {
		msg = resErrorHKARR[code]
	} else {
		msg = resErrorARR[code]
	}
	return msg
}

func GetLang(ctx iris.Context) string {
	l := ctx.Values().Get("lang")
	if l == nil {
		return ""
	} else {
		return l.(string)
	}
}
