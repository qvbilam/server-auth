package initialize

import (
	"auth-server/global"
	"fmt"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	enTranslations "github.com/go-playground/validator/v10/translations/en"
	zhTranslations "github.com/go-playground/validator/v10/translations/zh"
	"go.uber.org/zap"
	"reflect"
	"regexp"
	"strings"
)

func InitValidate() {
	if err := initValidateTran("zh"); err != nil {
		zap.S().Errorf("翻译器初始化失败: %s", err.Error())
	}
	initCustomValidate()
}

func initValidateTran(locale string) error {
	// 修改 validator 引擎属性， 实现定制
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		zhT := zh.New() // 中文翻译器
		enT := en.New() // 英文翻译器

		// 注册一个获取json tag的自定义方法
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})

		// 第一个参数是备用（fallback）的语言环境
		// 后面的参数是应该支持的语言环境（支持多个）
		// uni := ut.New(zhT, zhT) 也是可以的
		uni := ut.New(enT, zhT, enT)
		global.Trans, ok = uni.GetTranslator(locale)
		if !ok {
			return fmt.Errorf("uni GetTranslatir(%s)", locale)
		}

		switch locale {
		case "en":
			// enTranslations "github.com/go-playground/validator/v10/translations/en"
			_ = enTranslations.RegisterDefaultTranslations(v, global.Trans)
		case "zh":
			// zhTranslations "github.com/go-playground/validator/v10/translations/zh"
			_ = zhTranslations.RegisterDefaultTranslations(v, global.Trans)
		default:
			_ = enTranslations.RegisterDefaultTranslations(v, global.Trans)
		}
	}

	return nil
}

func initCustomValidate() {
	// 注册自定义验证器
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		_ = v.RegisterValidation("mobile", validateMobile) // 注册手机号验证(自定义名, 规则函数)
		// 自定义错误
		_ = v.RegisterTranslation("mobile", global.Trans, func(ut ut.Translator) error {
			return ut.Add("mobile", "{0} 非法手机号码", true)
		}, func(ut ut.Translator, fe validator.FieldError) string {
			t, _ := ut.T("mobile", fe.Field())
			return t
		})
	}
}

func validateMobile(f validator.FieldLevel) bool {
	mobile := f.Field().String() // 获取获取手机号
	// 自定义表达式匹配
	if ok, _ := regexp.MatchString(`/^(13[0-9]|14[579]|15[0-3,5-9]|16[6]|17[0135678]|18[0-9]|19[89])\\d{8}$/`, mobile); !ok {
		return true
	}

	return true
}
