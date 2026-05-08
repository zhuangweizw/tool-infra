package jwts

import (
	"github.com/kataras/iris/v12"
	"gitlab.richmall.com.cn/tool/infra/base"
	"strings"
)

type Interceptor struct {
}

func ServeHTTP(ctx iris.Context) {
	path := ctx.Path()
	// 过滤静态资源、login接口、首页等...不需要验证
	if checkURL(path) || strings.Contains(path, "/static") {
		ctx.Next()
		return
	}
	// jwt token拦截
	if !Serve(ctx) {
		return
	}
	user, ok := ParseToken(ctx)
	if !ok {
		base.Error(ctx, base.ResCodeTokenParseError, base.TokenParseFailurAndInvalid, nil)
		ctx.StopExecution()
		return
	}
	ctx.Values().Set("user_id", user.Id)
	ctx.Values().Set("username", user.Username)
	// Pass to real API
	ctx.Next()
}

/*
*
return

	true:则跳过不需验证，如登录接口等...
	false:需要进一步验证
*/
func checkURL(reqPath string) bool {
	//config := iris.YAML("conf/app.yml")
	//ignoreURLs := config.GetOther()["ignoreURLs"].([]interface{})
	jwtSetting := base.GetJwtSetting()
	if !jwtSetting.OpenJwt { //是否开启jwt认证
		return true
	}
	for _, v := range jwtSetting.IgnoreURL {
		if strings.Contains(reqPath, v) {
			return true
		}
	}
	return false
}
