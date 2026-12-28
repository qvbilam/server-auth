package router

import (
	"auth-server/app/api"
	"github.com/gin-gonic/gin"
)

func InitPublicRouter(Router *gin.RouterGroup) {
	publicRouter := Router.Group("")
	{
		publicRouter.POST("auth/account", api.CreateAuth)
		publicRouter.POST("auth/check", api.CheckAuth)
	}
}
