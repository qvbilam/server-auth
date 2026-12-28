package main

import (
	"auth-server/global"
	"auth-server/initialize"
	"fmt"
	"go.uber.org/zap"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	initialize.InitConfig()
	initialize.InitLogger()
	initialize.InitDatabase()
	r := initialize.InitRouter()

	name := global.ServerConfig.Name
	host := "0.0.0.0"
	port := global.ServerConfig.Port
	// 启动服务
	go func() {
		zap.S().Infof("%s start listen: %s:%d", name, host, port)
		if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
			zap.S().Panic("%s 服务启动失败: %s", name, err.Error())
		}
	}()
	// 监听结束
	quit := make(chan os.Signal)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	zap.S().Info("服务注销成功")
}
