package initialize

import (
	"auth-server/app/router"
	"auth-server/global"
	"github.com/gin-gonic/gin"
	"net/http"
)

func InitRouter() *gin.Engine {
	// 1. 设置运行模式
	if global.ServerConfig.Product {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode) // 本地开启 Debug
	}

	// 2. 使用 gin.New() 替代 gin.Default()，以便自定义日志
	r := gin.New()

	// 3. 必须手动加上 Recovery 中间件，防止 panic 导致程序崩溃
	r.Use(gin.Recovery())

	// 4. 按环境配置日志中间件
	if global.ServerConfig.Product {
		// 生产环境：跳过状态码为 200 的日志，只打印非 200 的
		r.Use(gin.LoggerWithConfig(gin.LoggerConfig{
			Skip: func(c *gin.Context) bool {
				return c.Writer.Status() == http.StatusOK
			},
		}))
	} else {
		// 非生产环境：打印所有日志
		//r.Use(gin.Logger())
	}

	router.InitBaseUrl(r.Group(global.ServerConfig.Prefix))
	publicGroup := r.Group(global.ServerConfig.Prefix)
	router.InitPublicRouter(publicGroup)

	return r
}
