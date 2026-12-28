package global

import (
	"auth-server/config"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-redis/redis/v8"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"gorm.io/gorm"
)

var (
	Trans        ut.Translator // 表单验证
	ServerConfig *config.ServerConfig
	MainDB       *gorm.DB
	ActivityDB   *gorm.DB
	Redis        redis.Client
	Bundle       *i18n.Bundle
)
