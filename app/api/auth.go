package api

import (
	"auth-server/app/biz"
	"auth-server/app/validate"
	"github.com/gin-gonic/gin"
)

func CreateAuth(ctx *gin.Context) {
	var request validate.AuthCreate
	if err := ctx.ShouldBind(&request); err != nil {
		HandleValidateError(ctx, err)
		return
	}
	b := biz.Auth{Ctx: ctx}
	if err := b.Create(&request); err != nil {
		HandleGrpcErrorToHttp(ctx, err)
	}
	SuccessNotContent(ctx)
}

func CheckAuth(ctx *gin.Context) {
	var request validate.AuthCheck
	if err := ctx.ShouldBind(&request); err != nil {
		HandleValidateError(ctx, err)
		return
	}

	b := biz.Auth{Ctx: ctx}
	result := b.Check(&request)
	SuccessNotMessage(ctx, gin.H{"result": result})
}
