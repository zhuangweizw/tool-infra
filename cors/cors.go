package cors

import (
	"github.com/kataras/iris/v12/context"
)

func Mycors() context.Handler {
	return func(ctx *context.Context) {
		(*ctx).Header("Access-Control-Allow-Origin", "*")
		(*ctx).Header("Access-Control-Allow-Methods", "HEAD, GET, POST, PUT, PATCH, DELETE")
		(*ctx).Header("Access-Control-Allow-Headers", "*")
		(*ctx).Header("Access-Control-Allow-Credentials", "true")
		
		if (*ctx).Method() == "OPTIONS" {
			(*ctx).StatusCode(204)
			return
		}
		
		(*ctx).Next()
	}
}
