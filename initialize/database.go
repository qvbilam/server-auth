package initialize

import (
	"auth-server/global"
	"fmt"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
	"log"
	"os"
	"time"
)

func InitDatabase() {
	initMainDB()
}

func initMainDB() {
	var err error
	User := global.ServerConfig.DBConfig.User
	Password := global.ServerConfig.DBConfig.Password
	Host := global.ServerConfig.DBConfig.Host
	Port := global.ServerConfig.DBConfig.Port
	Database := global.ServerConfig.DBConfig.Database.Main

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local", User, Password, Host, Port, Database)
	global.MainDB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true, // 表名不带s
		},
		Logger:               getLog(),
		FullSaveAssociations: false, // 不设置外健
	})

	if err != nil {
		zap.S().Panicf("连接数据库异常: %s", err.Error())
	}
}

func getLog() logger.Interface {
	return logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             3000 * time.Millisecond, // 慢 SQL 阈值 (需引入 time 包)
			LogLevel:                  logger.Warn,             // 日志级别
			IgnoreRecordNotFoundError: true,                    // 忽略 ErrRecordNotFound 错误
			Colorful:                  true,                    // 是否开启彩色打印
		},
	)
}
