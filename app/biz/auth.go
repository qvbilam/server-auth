package biz

import (
	"auth-server/app/model"
	"auth-server/app/validate"
	"auth-server/global"
	"auth-server/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"time"
)

type Auth struct {
	Ctx *gin.Context
}

func (b *Auth) Create(request *validate.AuthCreate) error {
	entity := model.Account{
		Name:      request.Name,
		Remark:    request.Remark,
		IsAllowed: request.IsAllowed,
	}

	if res := global.MainDB.Create(&entity); res.RowsAffected == 0 {
		zap.S().Errorf("创建账号失败: %s", res.Error.Error())
		return status.Errorf(codes.Internal, "创建账号失败")
	}

	token, err := CreateJwtToken(entity.ID, entity.Name)
	if err != nil {
		zap.S().Errorf("生成token失败: %s", err.Error())
		return status.Errorf(codes.Internal, "生成token失败")
	}

	global.MainDB.Model(model.Account{}).Where(model.Account{ID: entity.ID}).Updates(model.Account{Token: token})
	return nil
}

func (b *Auth) Check(request *validate.AuthCheck) bool {
	result := true
	reason := ""
	err := b.checkAccount(request)
	if err != nil {
		result = false
		reason = status.Convert(err).Message()
	}
	// 记录日志
	logEntity := model.AccountLog{
		Name:      request.Name,
		CheckIP:   utils.GetClientIP(b.Ctx),
		Result:    result,
		Token:     request.Token,
		Reason:    reason,
		CreatedAt: time.Time{},
	}
	global.MainDB.Save(&logEntity)
	return result
}

func (b *Auth) checkAccount(request *validate.AuthCheck) error {
	entity := model.Account{}
	if res := global.MainDB.Where(model.Account{
		Name: request.Name,
	}).First(&entity); res.RowsAffected == 0 {
		return status.Errorf(codes.NotFound, "账号不存在")
	}
	if !entity.IsAllowed {
		return status.Errorf(codes.Aborted, "账号不允许使用")
	}

	if entity.ExpiredAt != "" {
		expiredAt, err := time.Parse("2006-01-02 15:04:05", entity.ExpiredAt)
		if err != nil {
			zap.S().Errorf("账号到期时间格式错误: %s", entity.ExpiredAt)
			return status.Errorf(codes.Internal, "账号到期时间格式错误: %v", err)
		}
		if time.Now().After(expiredAt) {
			return status.Errorf(codes.Aborted, "账号已过期")
		}
	}

	if entity.Token != "" && entity.Token != request.Token {
		user, err := ParseJwtToken(request.Token)
		if err != nil {
			zap.S().Errorf("解析token失败: %s", err.Error())
			return status.Errorf(codes.Internal, "解析token失败")
		}
		if user.Name != entity.Name {
			return status.Errorf(codes.Aborted, "token账户不匹配")
		}
	}

	global.MainDB.Model(model.Account{}).Where(model.Account{ID: entity.ID}).Updates(model.Account{
		LastCheckAt: time.Now().Format(time.DateTime),
		LastCheckIP: utils.GetClientIP(b.Ctx),
	})
	return nil
}
