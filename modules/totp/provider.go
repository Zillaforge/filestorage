package totp

import (
	"context"
	auth "filestorage/authentication"
	authCom "filestorage/authentication/common"
	cnt "filestorage/constants"
	"filestorage/modules/totp/common"
	iamOTP "filestorage/modules/totp/iam"
	iserviceOTP "filestorage/modules/totp/iservice"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
)

type Provider interface {
	Validate() bool
}

var _providers map[string]Provider

func Init() {
	const basicMode string = "basic"
	const iserviceMode string = "iservice"

	// 初始化 providers Map
	_providers = make(map[string]Provider)

	// 根據 authentication.otp.rules 依序建立對應的 Provider 並且儲存在 _provider Map 中。
	// 當前僅支援兩種模式（iam、iservice）
	rules := mviper.Get("authentication.otp.rules")
	if rulesArray, ok := rules.([]interface{}); ok {
		for _, rule := range rulesArray {
			if ruleMap, ok := rule.(map[string]interface{}); ok {
				if _, ok := ruleMap["namespace"].(string); !ok {
					continue
				}
				if _, ok := ruleMap["mode"].(string); !ok {
					continue
				}
				if ruleMap["mode"].(string) == iserviceMode {
					if _, ok := ruleMap["host"].(string); !ok {
						continue
					}
					if _, ok := ruleMap["application"].(string); !ok {
						continue
					}
					if _, ok := ruleMap["application_credential"].(string); !ok {
						continue
					}
				}
				switch ruleMap["mode"].(string) {
				case basicMode:
					_providers[ruleMap["namespace"].(string)] = &iamOTP.Handler{}
				case iserviceMode:
					_providers[ruleMap["namespace"].(string)] = &iserviceOTP.Handler{
						Host:                  ruleMap["host"].(string),
						Application:           ruleMap["application"].(string),
						ApplicationCredential: ruleMap["application_credential"].(string),
					}
				}
			}
		}
	}
}

func GetHandler(ctx context.Context, input *common.MfaInput) (p Provider, err error) {
	if _providers == nil {
		Init()
	}

	getUserInput := &authCom.GetUserInput{
		ID: input.UserID,
	}
	getUserOutput, err := auth.Use().GetUser(ctx, getUserInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "auth.Use().GetUserID(...)"),
			zap.String(cnt.RequestID, ctx.Value(cnt.RequestID).(string)),
			zap.Any("input", getUserInput),
		).Error(err.Error())
		return
	}

	switch provider := _providers[getUserOutput.Namespace].(type) {
	case *iamOTP.Handler:
		provider.Secret = getUserOutput.MfaSecret
		provider.PassCode = input.PassCode
		return provider, nil
	case *iserviceOTP.Handler:
		provider.PassCode = input.PassCode
		provider.Account = input.Account
		return provider, nil
	default:
	}
	return nil, tkErr.New(cnt.ModuleInternalServerErr)
}
