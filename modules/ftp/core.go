package ftp

import (
	"context"
	auth "filestorage/authentication"
	authCom "filestorage/authentication/common"
	cnt "filestorage/constants"
	"filestorage/logger"
	ldapMod "filestorage/modules/ldap"
	"filestorage/modules/totp"
	totpCom "filestorage/modules/totp/common"
	"filestorage/utility"
	"fmt"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"goftp.io/server/v2"
	"goftp.io/server/v2/driver/file"
	cs "github.com/Zillaforge/cloudstorageclient/v2/cloudstorage"
	"github.com/Zillaforge/cloudstorageclient/v2/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/flatten"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type IAMPerm struct {
	ProjectExtraKey string
	_               struct{}
}

var (
	_system_buckets map[string]bool
	_system_folders map[string]bool
)

func (iam IAMPerm) CheckPasswd(ctx *server.Context, name string, password string) (bool, error) {
	var (
		_otpEnable       = mviper.GetBool("authentication.otp.enable")
		startTime        = time.Now()
		accessLogMessage = ""
		requestID        = tkUtils.GenRequestID("")
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), fmt.Sprintf("FTP CheckPasswd: %s", name))
	defer f(tracer.Attributes{
		cnt.RequestID: requestID,
	})
	defer func() {
		userID := ""
		ctx := tracer.StartEntryContext(tracer.EmptyRequestID)
		// 利用 User Account 換取 User ID
		getUserIDInput := &authCom.GetUserIDInput{
			Account: name,
		}
		getUserIDOutput, getUserIDErr := auth.Use().GetUserID(ctx, getUserIDInput)
		if getUserIDErr != nil {
			if e, ok := tkErr.IsError(getUserIDErr); ok &&
				e.Code() == cnt.AuthUserNotFoundErrCode {
				getUserByExtraInput := &authCom.GetUserByExtraInput{
					Key:   "iservice.hostAccount",
					Value: name,
				}
				getUserByExtraOutput, getUserByExtraErr := auth.Use().GetUserByExtra(ctx, getUserByExtraInput)
				if getUserByExtraErr != nil {
					zap.L().With(
						zap.String(cnt.Module, "auth.Use().GetUserByExtra(...)"),
						zap.Any("input", getUserByExtraInput),
					).Error(getUserByExtraErr.Error())
					return
				}
				userID = getUserByExtraOutput.UserID
			} else {
				zap.L().With(
					zap.String(cnt.Module, "auth.Use().GetUserID(...)"),
					zap.Any("input", getUserIDInput),
				).Error(getUserIDErr.Error())
				return
			}
		} else {
			userID = getUserIDOutput.ID
		}

		params := logger.NewAccessParams()
		params.Meta.Latency = time.Since(startTime).String()
		params.SetTriggerType(logger.Manual)
		params.SetRequestID(requestID)
		params.SetUserID(userID)

		// 若 accessLogMessage 不為空，表示有錯誤
		if accessLogMessage == "" {
			params.SetAccessLoggerInfo(cnt.UserFTPLogin)
		} else {
			params.Action.Message = accessLogMessage
			params.SetAccessLoggerInfo(cnt.UserFTPLoginFailed)
		}

		params.Writer(mviper.GetString("filestorage.logger.access_log.ftp.filename"))
	}()

	otpAuth := &otpAuth{
		password: password,
	}
	if _otpEnable {
		otpAuth.Parse(password)
	}

	bindInput := &ldapMod.BindInput{
		Account:  name,
		Password: otpAuth.password,
	}
	bindOutput, bindErr := ldapMod.Bind(tc, bindInput)
	if bindErr != nil {
		// 紀錄登入失敗訊息
		accessLogMessage = fmt.Sprintf("ldap authentication failed for user %s", name)

		return false, bindErr
	}

	if _otpEnable {
		// 若密碼正確，則驗證 OTP 六碼
		mfaInput := &totpCom.MfaInput{
			Account:  name,
			UserID:   bindOutput.UserID,
			PassCode: otpAuth.otpCode,
		}
		totpHandler, err := totp.GetHandler(tc, mfaInput)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Module, "totp.GetHandler(...)"),
				zap.String(cnt.RequestID, tc.Value(cnt.RequestID).(string)),
				zap.Any("input", mfaInput),
			).Error(err.Error())
			return false, err
		}
		if !totpHandler.Validate() {

			// 紀錄登入失敗訊息
			accessLogMessage = fmt.Sprintf("invalid otp code provided by %s", name)

			err = tkErr.New(cnt.FTPModuleOTPCodeIsIncorrectErr)
			zap.L().With(
				zap.String(cnt.Module, "totpHandler.Validate(...)"),
				zap.String(cnt.RequestID, tc.Value(cnt.RequestID).(string)),
				zap.Any("input", mfaInput),
			).Error(err.Error())
			return false, err
		}
	}

	ctx.Sess.Data[cnt.RequestID] = requestID
	ctx.Sess.Data[cnt.CtxUserID] = bindOutput.UserID
	ctx.Sess.Data[cnt.CtxProjectExtraKey] = iam.ProjectExtraKey
	ctx.Data[tracer.TracerContext] = tc

	getProjectMapByUserErr := getProjectMapByUser(ctx)
	if getProjectMapByUserErr != nil {
		return false, getProjectMapByUserErr
	}

	return bindOutput.UserID != "", nil
}

func getProjectMapByUser(ctx *server.Context) (err error) {
	var (
		tc              = ctx.Data[tracer.TracerContext].(context.Context)
		requestID       = utility.MustGetContextRequestID(tc)
		userID          = ctx.Sess.Data[cnt.CtxUserID].(string)
		projectExtraKey = ctx.Sess.Data[cnt.CtxProjectExtraKey].(string)
	)
	tc, f := tracer.StartWithContext(tc, fmt.Sprintf("FTP getProjectMapByUser: %s", userID))
	defer f(tracer.Attributes{
		tracer.RequestID: requestID,
	})

	projectIDMap := make(map[string]string)
	projectNameMap := make(map[string]string)
	projectRoleMap := make(map[string]string)

	listMembershipsInput := &authCom.ListMembershipsInput{
		UserID: userID,
	}
	listMembershipsOutput, err := auth.Use().ListMembershipsByUser(tc, listMembershipsInput)
	if err != nil {
		return err
	}
	for _, mInfo := range listMembershipsOutput.Memberships {
		flattenExtra, flattenErr := flatten.Flatten(mInfo.Extra, "", flatten.DotStyle)
		if flattenErr != nil {
			continue
		}
		if pName, ok := flattenExtra[projectExtraKey]; ok {
			projectNameMap[mInfo.ProjectID] = pName.(string)
			projectIDMap[pName.(string)] = mInfo.ProjectID
		} else {
			projectNameMap[mInfo.ProjectID] = mInfo.ProjectID
			projectIDMap[mInfo.ProjectID] = mInfo.ProjectID
		}
		projectRoleMap[mInfo.ProjectID] = mInfo.TenantRole

		getProjectInput := &pb.CSProjectInput{
			ProjectID: mInfo.ProjectID,
		}
		getProjectOutput, err := cs.GetProject(getProjectInput, tc)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Module, "cs.GetProject(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getProjectInput),
			).Error(err.Error())
			return tkErr.New(cnt.ACLInternalServerErr)
		}

		if getProjectOutput.Blocked {
			projectRoleMap[mInfo.ProjectID] = cnt.Blocked.String()
		}

		if mInfo.Frozen {
			projectRoleMap[mInfo.ProjectID] = cnt.Frozen.String()
		}
	}

	ctx.Sess.Data[cnt.CtxProjectIDMap] = projectIDMap
	ctx.Sess.Data[cnt.CtxProjectNameMap] = projectNameMap
	ctx.Sess.Data[cnt.CtxProjectRoleMap] = projectRoleMap

	return
}

func Start(rootPath string, port int) {
	driver, err := newDriver(rootPath)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "newDriver(...)"),
			zap.String("rootPath", rootPath),
		).Error(err.Error())
		panic(err)
	}
	authentication := IAMPerm{
		ProjectExtraKey: mviper.GetString("filestorage.scopes.project_extra_key"),
	}
	serverOpts := &server.Options{
		Driver:    driver,
		Auth:      authentication,
		Perm:      server.NewSimplePerm("root", "root"),
		RateLimit: 1000000,
		Port:      port,
	}
	if mviper.GetBool("filestorage.ftp.tls.enable") {
		serverOpts.TLS = true
		serverOpts.CertFile = mviper.GetString("filestorage.ftp.tls.cert_path")
		serverOpts.KeyFile = mviper.GetString("filestorage.ftp.tls.key_path")
		serverOpts.ForceTLS = true
	}
	if mviper.GetBool("filestorage.ftp.passive_mode.enable") {
		serverOpts.PublicIP = mviper.GetString("filestorage.ftp.passive_mode.public_ip")
		serverOpts.PassivePorts = mviper.GetString("filestorage.ftp.passive_mode.passive_ports")
	}
	s, err := server.NewServer(serverOpts)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "server.NewServer(...)"),
			zap.Any("opts", serverOpts),
		).Error(err.Error())
		panic(err)
	}
	_system_buckets = make(map[string]bool)
	_system_folders = make(map[string]bool)
	for _, bucket := range mviper.GetStringSlice("filestorage.system_buckets") {
		_system_buckets[bucket] = true
	}
	for _, folder := range mviper.GetStringSlice("filestorage.system_folders") {
		_system_folders[folder] = true
	}
	if err := s.ListenAndServe(); err != nil {
		zap.L().With(
			zap.String(cnt.Module, "s.ListenAndServe(...)"),
		).Error(err.Error())
		panic(err)
	}
}

func newDriver(rootPath string) (server.Driver, error) {
	path, err := filepath.Abs(rootPath)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "filepath.Abs(...)"),
			zap.String("path", rootPath),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}
	return &CustomizedDriver{
		RootPath:   path,
		AccessMode: mviper.GetString("filestorage.scopes.access_mode"),
		OriginDriver: file.Driver{
			RootPath: path,
		},
	}, nil
}
