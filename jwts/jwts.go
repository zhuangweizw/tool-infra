package jwts

import (
	"fmt"
	"github.com/dgrijalva/jwt-go"
	"github.com/kataras/golog"
	"github.com/kataras/iris/v12"
	"github.com/pkg/errors"
	"gitlab.richmall.com.cn/tool/infra/base"
	"log"
	"strings"
	"sync"
	"time"
)

// iris provides some basic middleware, most for your learning courve.
// You can use any net/http compatible middleware with iris.FromStd wrapper.
//
// JWT net/http video tutorial for golang newcomers: https://www.youtube.com/watch?v=dgJFeqeXVKw
//
// Unlike the other middleware, this middleware was cloned from external source: https://github.com/auth0/go-jwt-middleware
// (because it used "context" to define the user but we don't need that so a simple iris.FromStd wouldn't work as expected.)
// jwt_test.go also didn't created by me:
// 28 Jul 2016
// @heralight heralight add jwts unit test.
//
// So if this doesn't works for you just try other net/http compatible middleware and bind it via `iris.FromStd(myHandlerWithNext)`,
// It's here for your learning curve.

type (
	// A function called whenever an error is encountered
	errorHandler func(iris.Context, string)

	// TokenExtractor is a function that takes a context as input and returns
	// either a token or an error.  An error should only be returned if an attempt
	// to specify a token was found, but the information was somehow incorrectly
	// formed.  In the case where a token is simply not present, this should not
	// be treated as an error.  An empty string should be returned in that case.
	TokenExtractor func(iris.Context) (string, error)

	// Middleware the middleware for JSON Web tokens authentication method
	Jwts struct {
		Config Config
	}
)

var (
	jwts *Jwts
	lock sync.Mutex
)

// Serve the middleware's action
func Serve(ctx iris.Context) bool {
	ConfigJWT()
	if err := jwts.CheckJWT(ctx); err != nil {
		golog.Errorf("Check jwt error, %s", err)
		return false
	}
	return true
	// If everything ok then call next.
	//ctx.Next()
}

// 解析token的信息为当前用户
func ParseToken(ctx iris.Context) (*User, bool) {
	mapClaims := (jwts.Get(ctx).Claims).(jwt.MapClaims)

	id, ok1 := mapClaims["id"].(string)
	username, ok2 := mapClaims["username"].(string)

	//golog.Infof("*** MapClaims=%v, [id=%f, ok1=%t]; [username=%s, ok2=%t]", mapClaims, id, ok1, username, ok2)
	if !ok1 || !ok2 {
		base.Error(ctx, base.ResCodeTokenParseError, base.TokenParseFailur, nil)
		return nil, false
	}

	user := User{
		Id:       id,
		Username: username,
	}
	return &user, true
}

// below 3 method is get token from url
// FromAuthHeader is a "TokenExtractor" that takes a give context and extracts
// the JWT token from the Authorization header.
func FromAuthHeader(ctx iris.Context) (string, error) {
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" {
		return "", nil // No error, just no token
	}

	// TODO: Make this a bit more robust, parsing-wise
	authHeaderParts := strings.Split(authHeader, " ")
	if len(authHeaderParts) != 2 || strings.ToLower(authHeaderParts[0]) != "bearer" {
		return "", fmt.Errorf("Authorization header format must be Bearer {token}")
	}

	return authHeaderParts[1], nil
}

// below 3 method is get token from url
// FromParameter returns a function that extracts the token from the specified
// query string parameter
func FromParameter(param string) TokenExtractor {
	return func(ctx iris.Context) (string, error) {
		return ctx.URLParam(param), nil
	}
}

// below 3 method is get token from url
// FromFirst returns a function that runs multiple token extractors and takes the
// first token it finds
func FromFirst(extractors ...TokenExtractor) TokenExtractor {
	return func(ctx iris.Context) (string, error) {
		for _, ex := range extractors {
			token, err := ex(ctx)
			if err != nil {
				return "", err
			}
			if token != "" {
				return token, nil
			}
		}
		return "", nil
	}
}

func (m *Jwts) logf(format string, args ...interface{}) {
	if m.Config.Debug {
		log.Printf(format, args...)
	}
}

// Get returns the user (&token) information for this client/request
func (m *Jwts) Get(ctx iris.Context) *jwt.Token {
	return ctx.Values().Get(m.Config.ContextKey).(*jwt.Token)
}

// CheckJWT the main functionality, checks for token
func (m *Jwts) CheckJWT(ctx iris.Context) error {
	if !m.Config.EnableAuthOnOptions {
		if ctx.Method() == "OPTIONS" {
			return nil
		}
	}
	// Use the specified token extractor to extract a token from the request
	token, err := m.Config.Extractor(ctx)
	// If an error occurs, call the error handler and return an error
	if err != nil {
		m.logf("Error extracting JWT: %v", err)
		m.Config.ErrorHandler(ctx, base.TokenExactFailur)
		return fmt.Errorf("Error extracting token: %v", err)
	}

	// If the token is empty...
	if token == "" {
		// Check if it was required
		if m.Config.CredentialsOptional {
			m.logf("  No credentials found (CredentialsOptional=true)")
			// No error, just no token (and that is ok given that CredentialsOptional is true)
			return nil
		}

		m.logf("  Error: No credentials found (CredentialsOptional=false)")
		// If we get here, the required token is missing
		m.Config.ErrorHandler(ctx, base.TokenParseFailurAndEmpty)
		return fmt.Errorf(base.TokenParseFailurAndEmpty)
	}

	// Now parse the token

	parsedToken, err := jwt.Parse(token, m.Config.ValidationKeyGetter)
	// Check if there was an error in parsing...
	if err != nil {
		m.logf("Error parsing token1: %v", err)
		m.Config.ErrorHandler(ctx, base.TokenExpire)
		return fmt.Errorf("Error parsing token2: %v", err)
	}

	if m.Config.SigningMethod != nil && m.Config.SigningMethod.Alg() != parsedToken.Header["alg"] {
		message := fmt.Sprintf("Expected %s signing method but token specified %s",
			m.Config.SigningMethod.Alg(),
			parsedToken.Header["alg"])
		m.logf("Error validating token algorithm: %s", message)
		m.Config.ErrorHandler(ctx, base.TokenParseFailur) // 算法错误
		return fmt.Errorf("Error validating token algorithm: %s", message)
	}

	// Check if the parsed token is valid...
	if !parsedToken.Valid {
		m.logf(base.TokenParseFailurAndInvalid)
		m.Config.ErrorHandler(ctx, base.TokenParseFailurAndInvalid)
		return fmt.Errorf(base.TokenParseFailurAndInvalid)
	}

	if m.Config.Expiration {
		if claims, ok := parsedToken.Claims.(jwt.MapClaims); ok {
			if expired := claims.VerifyExpiresAt(time.Now().Unix(), true); !expired {
				return fmt.Errorf(base.TokenExpire)
			}
		}
	}

	//m.logf("JWT: %v", parsedToken)

	// If we get here, everything worked and we can set the
	// user property in context.
	ctx.Values().Set(m.Config.ContextKey, parsedToken)

	return nil
}

// ------------------------------------------------------------------------
// ------------------------------------------------------------------------

// OnError default error handler
//
//	func OnError(ctx context.Context, err string) {
//		supports.Error(ctx, iris.StatusUnauthorized, supports.Token_Failur, nil)
//	}
//
// jwt中间件配置
func ConfigJWT() {
	jwtSetting := base.GetJwtSetting()
	if jwts != nil {
		return
	}

	lock.Lock()
	defer lock.Unlock()

	if jwts != nil {
		return
	}

	c := Config{
		ContextKey: DefaultContextKey,
		//这个方法将验证jwt的token
		ValidationKeyGetter: func(token *jwt.Token) (interface{}, error) {
			//自己加密的秘钥或者说盐值
			return []byte(jwtSetting.Secret), nil
		},
		//设置后，中间件会验证令牌是否使用特定的签名算法进行签名
		//如果签名方法不是常量，则可以使用ValidationKeyGetter回调来实现其他检查
		//重要的是要避免此处的安全问题：https://auth0.com/blog/2015/03/31/critical-vulnerabilities-in-json-web-token-libraries/
		//加密的方式
		SigningMethod: jwt.SigningMethodHS256,
		//验证未通过错误处理方式
		ErrorHandler: func(ctx iris.Context, errMsg string) {
			base.Error(ctx, 401, errMsg, nil)
		},
		// 指定func用于提取请求中的token
		Extractor: FromAuthHeader,
		// if the token was expired, expiration error will be returned
		Expiration:          true,
		Debug:               true,
		EnableAuthOnOptions: false,
	}
	jwts = &Jwts{Config: c}
	//return &Jwts{Config: c}
}

type Claims struct {
	Id       string `json:"id"`
	Username string `json:"username"`
	App      string `json:"app"`
	jwt.StandardClaims
}

// 在登录成功的时候生成token
func GenerateToken(user *User) (string, int64, error) {
	jwtSetting := base.GetJwtSetting()
	duration := jwtSetting.JwtTimeout
	if user.Zoom > 0 {
		duration = duration * int64(user.Zoom)
	}
	expireTime := time.Now().Add(time.Duration(duration) * time.Second)
	claims := Claims{
		user.Id,
		user.Username,
		user.App,
		jwt.StandardClaims{
			ExpiresAt: expireTime.Unix(),
			Issuer:    "iris-casbins-jwt",
		},
	}
	tokenClaims := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := tokenClaims.SignedString([]byte(jwtSetting.Secret))
	return token, expireTime.Unix(), err
}

func GenerateRefreshToken(user *User) (string, error) {
	jwtSetting := base.GetJwtSetting()
	duration := jwtSetting.RefreshTimeout
	if user.Zoom > 0 {
		duration = duration * int64(user.Zoom)
	}
	expireTime := time.Now().Add(time.Duration(duration) * time.Second)
	claims := Claims{
		user.Id,
		user.Username,
		user.App,
		jwt.StandardClaims{
			ExpiresAt: expireTime.Unix(),
			Issuer:    "iris-casbins-jwt",
		},
	}
	tokenClaims := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := tokenClaims.SignedString([]byte(jwtSetting.RefreshSecret))
	return token, err
}

func ParseAccessToken(tokenString string) (*User, error) {
	jwtSetting := base.GetJwtSetting()
	if tokenString == "" {
		return nil, errors.New(base.TokenParseFailurAndEmpty)
	}
	claims := Claims{}
	_, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New(base.TokenParseFailurAndInvalid)
		}
		return []byte(jwtSetting.Secret), nil
	})
	if err != nil {
		return nil, err
	}
	user := User{
		Id:       claims.Id,
		Username: claims.Username,
		App:      claims.App,
	}
	return &user, err
}

// 解析刷新token
func ParseRefreshToken(tokenString string) (*User, error) {
	jwtSetting := base.GetJwtSetting()
	if tokenString == "" {
		return nil, errors.New(base.TokenParseFailurAndEmpty)
	}
	claims := Claims{}
	_, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New(base.TokenParseFailurAndInvalid)
		}
		return []byte(jwtSetting.RefreshSecret), nil
	})
	if err != nil {
		return nil, err
	}
	user := User{
		Id:       claims.Id,
		Username: claims.Username,
		App:      claims.App,
	}
	return &user, err
}

func GenerateCustomToken(user *User, secret string, timeOut int64) (string, int64, error) {
	duration := timeOut
	if user.Zoom > 0 {
		duration = duration * int64(user.Zoom)
	}
	expireTime := time.Now().Add(time.Duration(duration) * time.Second)
	claims := Claims{
		user.Id,
		user.Username,
		user.App,
		jwt.StandardClaims{
			ExpiresAt: expireTime.Unix(),
			Issuer:    "iris-casbins-jwt",
		},
	}
	tokenClaims := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := tokenClaims.SignedString([]byte(secret))
	return token, expireTime.Unix(), err
}

func ParseCustomToken(tokenString string, secret string) (*User, error) {
	if tokenString == "" {
		return nil, errors.New(base.TokenParseFailurAndEmpty)
	}
	claims := Claims{}
	_, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New(base.TokenParseFailurAndInvalid)
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	user := User{
		Id:       claims.Id,
		Username: claims.Username,
		App:      claims.App,
	}
	return &user, err
}
