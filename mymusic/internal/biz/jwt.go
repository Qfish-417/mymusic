package biz

import "github.com/golang-jwt/jwt/v4"

// @secreKey:JWT加解密秘钥
// @iat：时间截
// @seconds:过期时间，单位秒
// @payload:数据载体
func GetJwtToken(secretKey string, iat, seconds int64, userId any, role string) (string, error) {
	claims := make(jwt.MapClaims)
	claims["exp"] = iat + seconds
	claims["iat"] = iat
	claims["userId"] = userId
	claims["role"] = role
	token := jwt.New(jwt.SigningMethodHS256)
	token.Claims = claims
	return token.SignedString([]byte(secretKey))
}
