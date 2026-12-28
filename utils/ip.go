package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/thinkeridea/go-extend/exnet"
)

func GetClientIP(ctx *gin.Context) string {
	r := ctx.Request
	ip := exnet.ClientPublicIP(r)
	if ip == "" {
		ip = exnet.ClientIP(r)
	}
	return ip
}
