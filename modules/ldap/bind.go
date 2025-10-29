package ldap

import (
	"context"
	auth "filestorage/authentication"
	authCom "filestorage/authentication/common"
	cnt "filestorage/constants"
	"filestorage/utility"
	"fmt"

	"github.com/go-ldap/ldap/v3"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

var (
	_ldapAttrKeyOfUserID = "userID"
)

type BindInput struct {
	Account  string
	Password string
	_        struct{}
}

type BindOutput struct {
	UserID string
	_      struct{}
}

/*
Bind is responsible for verifying account and password

errors:
- 16030000(internal server error)
- 16030001(invalid credential)
- 16030002(user id not found)
- 16030003(user has been frozen)
- 16030004(user not found)
*/
func Bind(ctx context.Context, input *BindInput) (output *BindOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = utility.MustGetContextRequestID(ctx)
	)
	output = &BindOutput{}
	_, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})

	// 建立 LDAP 連線
	addr := mviper.GetString("authentication.ldap.host")
	conn, dialURLErr := ldap.DialURL(addr)
	if dialURLErr != nil {
		err = tkErr.New(cnt.ModuleLDAPInternalServerErr).WithInner(dialURLErr)
		zap.L().With(
			zap.String(cnt.Controller, "ldap.DialURL((...)"),
			zap.String("addr", addr),
		).Error(err.Error())
		return
	}

	// 驗證使用者資訊
	if bindErr := conn.Bind(fmt.Sprintf("cn=%s", input.Account), input.Password); bindErr != nil {
		if e, ok := bindErr.(*ldap.Error); ok {
			switch e.ResultCode {
			case ldap.LDAPResultInvalidCredentials, ldap.ErrorEmptyPassword:
				err = tkErr.New(cnt.ModuleLDAPInvalidCredentialErr, input.Account)
				return
			}
		}
		err = tkErr.New(cnt.ModuleLDAPInternalServerErr).WithInner(bindErr)
		zap.L().With(
			zap.String(cnt.Authentication, "p.ldapConn.Bind(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("username", input.Account),
			zap.String("password", input.Password),
		).Error(err.Error())
		return
	}

	// filter cn==account from base_dn and get 'userID' attribute
	searchRequest := &ldap.SearchRequest{
		BaseDN: mviper.GetString("authentication.ldap.base_dn"),
		Scope:  ldap.ScopeWholeSubtree,
		Filter: fmt.Sprintf("(&(cn=%s))", input.Account),
	}
	res, err := conn.Search(searchRequest)
	if len(res.Entries) == 0 {
		// 若 LDAP Search 沒有任何 Account 匹配且 search_by_extra_account 不為空時，
		// 嘗試使用 search_by_extra_account 作為搜尋條件在 Extra 中篩選匹配的使用者
		if mviper.GetString("authentication.ldap.search_by_extra_account") != "" {
			getUserByExtraInput := &authCom.GetUserByExtraInput{
				Key:   mviper.GetString("authentication.ldap.search_by_extra_account"),
				Value: input.Account,
			}
			getUserByExtraOutput, getUserByExtraErr := auth.Use().GetUserByExtra(ctx, getUserByExtraInput)
			if getUserByExtraErr != nil {
				if e, ok := tkErr.IsError(getUserByExtraErr); ok {
					switch e.Code() {
					case cnt.AuthUserHasBeenFrozenErrCode:
						return nil, tkErr.New(cnt.ModuleLDAPUserHasBeenFrozenErr)
					case cnt.AuthUserNotFoundErrCode:
						return nil, tkErr.New(cnt.ModuleLDAPUserNotFoundErr)
					}
				}
				zap.L().With(
					zap.String(cnt.Authentication, "auth.Use().GetUserByExtra(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", getUserByExtraInput),
				).Error(getUserByExtraErr.Error())
				return nil, tkErr.New(cnt.ModuleInternalServerErr)
			}
			output.UserID = getUserByExtraOutput.UserID
			return
		}
		err = tkErr.New(cnt.ModuleLDAPUserIDNotFoundErr, input.Account)
		zap.L().With(
			zap.String(cnt.Authentication, "len(res.Entries) == 0"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("searchRequest", searchRequest),
		).Error(err.Error())
		return
	} else {
		output.UserID = res.Entries[0].GetAttributeValue(_ldapAttrKeyOfUserID)
	}
	return
}
