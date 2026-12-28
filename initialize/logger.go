package initialize

import (
	"auth-server/global"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func InitLogger() {
	// 定义全局日志
	//logger, _ := zap.NewProduction()
	//zap.ReplaceGlobals(logger)

	zapLevel := zapcore.DebugLevel
	if global.ServerConfig.Product {
		zapLevel = zapcore.WarnLevel
	}

	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(zapLevel)
	cfg.Encoding = "json"

	logger, _ := cfg.Build()
	zap.ReplaceGlobals(logger)
}
