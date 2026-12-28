package utils

import (
	"errors"
	"github.com/dgrijalva/jwt-go"
)

type JWTCustomClaims struct {
	ID   int64
	Name string
	jwt.StandardClaims
}

type JWT struct {
	SigningKey []byte
}

var (
	TokenExpired     = errors.New("token is expired")
	TokenNotValidYet = errors.New("token not active yet")
	TokenMalformed   = errors.New("that is not even a token")
	TokenInvalid     = errors.New("could not handle this token")
)

// CreateToken 创建token
func (j *JWT) CreateToken(claims JWTCustomClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.SigningKey)
}

// ParseToken 解析token
func (j *JWT) ParseToken(tokenString string) (*JWTCustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTCustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		// 校验签名算法，防止 alg=none 攻击
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, TokenInvalid
		}
		return j.SigningKey, nil
	})

	if err != nil {
		if ve, ok := err.(*jwt.ValidationError); ok {
			switch {
			case ve.Errors&jwt.ValidationErrorExpired != 0:
				return nil, TokenExpired
			case ve.Errors&jwt.ValidationErrorNotValidYet != 0:
				return nil, TokenNotValidYet
			case ve.Errors&jwt.ValidationErrorMalformed != 0:
				return nil, TokenMalformed
			default:
				return nil, TokenInvalid
			}
		}
		return nil, TokenInvalid
	}

	if token != nil {
		if claims, ok := token.Claims.(*JWTCustomClaims); ok && token.Valid {
			return claims, nil
		}
		return nil, TokenInvalid
	}
	return nil, TokenInvalid
}
