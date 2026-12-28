package router

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func InitBaseUrl(Router *gin.RouterGroup) {
	baseRouter := Router.Group("")
	{
		baseRouter.GET("", func(ctx *gin.Context) {
			ctx.JSON(http.StatusOK, gin.H{
				"msg": "hello game-server",
			})
		})
		baseRouter.GET("ping", func(ctx *gin.Context) {
			ctx.JSON(http.StatusOK, gin.H{
				"msg": "pong",
			})
		})
		baseRouter.GET("version", func(ctx *gin.Context) {
			ctx.JSON(http.StatusOK, gin.H{
				"msg": "v1.0.0",
			})
		})
		baseRouter.GET("healthz", func(ctx *gin.Context) {
			ctx.JSON(http.StatusOK, gin.H{
				"msg": "ok",
			})
		})
	}
}
