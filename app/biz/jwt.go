package biz

import (
	"auth-server/global"
	"auth-server/utils"
	"github.com/dgrijalva/jwt-go"
)

func CreateJwtToken(ID int64, Name string) (string, error) {
	u := utils.JWT{SigningKey: []byte(global.ServerConfig.JWTConfig.Secret)}
	token, err := u.CreateToken(utils.JWTCustomClaims{
		ID:   ID,
		Name: Name,
		StandardClaims: jwt.StandardClaims{
			Issuer: global.ServerConfig.JWTConfig.Issuer,
		},
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

func ParseJwtToken(token string) (*utils.JWTCustomClaims, error) {
	u := utils.JWT{SigningKey: []byte(global.ServerConfig.JWTConfig.Secret)}
	return u.ParseToken(token)
}
