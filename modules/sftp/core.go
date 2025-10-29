package sftp

import (
	"bytes"
	auth "filestorage/authentication"
	authCom "filestorage/authentication/common"
	cnt "filestorage/constants"
	"filestorage/logger"
	ldapMod "filestorage/modules/ldap"
	"filestorage/modules/totp"
	totpCom "filestorage/modules/totp/common"
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"github.com/pkg/sftp"
	"go.uber.org/zap"
	"golang.org/x/crypto/ssh"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

var (
	_root_path      = ""
	_system_buckets map[string]bool
	_system_folders map[string]bool
)

func Start(rootPath string) {
	_otpEnable := mviper.GetBool("authentication.otp.enable")
	var (
		startTime = time.Now()
		requestID = tkUtils.GenRequestID("")
	)
	config := &ssh.ServerConfig{
		PublicKeyCallback: func(conn ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			var (
				requestID = tkUtils.GenRequestID("")
			)
			tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), fmt.Sprintf("SFTP PublicKeyCallback: %s", conn.User()))
			defer f(tracer.Attributes{
				cnt.RequestID: requestID,
			})

			// 利用 User Account 換取 User ID
			getUserIDInput := &authCom.GetUserIDInput{
				Account: conn.User(),
			}
			getUserIDOutput, getUserIDErr := auth.Use().GetUserID(tc, getUserIDInput)
			if getUserIDErr != nil {
				if e, ok := tkErr.IsError(getUserIDErr); ok {
					switch e.Code() {
					case cnt.AuthUserNotFoundErrCode:
						return nil, sftp.ErrSSHFxPermissionDenied
					}
				}
				zap.L().With(
					zap.String(cnt.Module, "auth.Use().GetUserID(...)"),
					zap.String(cnt.RequestID, tc.Value(cnt.RequestID).(string)),
					zap.Any("input", getUserIDInput),
				).Error(getUserIDErr.Error())
				return nil, sftp.ErrSSHFxFailure
			}

			// 利用 User ID 換取 RSA Public Key
			getPublicKeyByUserInput := &authCom.GetPublicKeyByUserInput{
				ID: getUserIDOutput.ID,
			}
			getPublicKeyByUserOutput, getPublicKeyByUserErr := auth.Use().GetPublicKeyByUser(tc, getPublicKeyByUserInput)
			if getPublicKeyByUserErr != nil {
				if e, ok := tkErr.IsError(getPublicKeyByUserErr); ok {
					switch e.Code() {
					}
				}
				zap.L().With(
					zap.String(cnt.Module, "auth.Use().GetPublicKeyByUser(...)"),
					zap.String(cnt.RequestID, tc.Value(cnt.RequestID).(string)),
					zap.Any("input", getPublicKeyByUserInput),
				).Error(getPublicKeyByUserErr.Error())
				return nil, sftp.ErrSSHFxFailure
			}

			// 依序驗證使用者在資料庫中每一把 RSA Public Key 與登入 SFTP 時使用的是否一致
			for len(getPublicKeyByUserOutput.PublicKey) > 0 {
				publicKeyInDB, _, _, rest, _ := ssh.ParseAuthorizedKey([]byte(getPublicKeyByUserOutput.PublicKey))
				if bytes.Equal(publicKeyInDB.Marshal(), key.Marshal()) {
					permission := make(map[string]string)
					permission[cnt.CtxUserID] = getUserIDOutput.ID
					return &ssh.Permissions{
						Extensions: permission,
					}, nil
				}
				getPublicKeyByUserOutput.PublicKey = string(rest)
			}
			return nil, sftp.ErrSSHFxPermissionDenied
		},
		KeyboardInteractiveCallback: func(conn ssh.ConnMetadata, client ssh.KeyboardInteractiveChallenge) (*ssh.Permissions, error) {
			var (
				requestID = tkUtils.GenRequestID("")
			)
			tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), fmt.Sprintf("SFTP KeyboardInteractiveCallback: %s", conn.User()))
			defer f(tracer.Attributes{
				cnt.RequestID: requestID,
			})

			questions := []string{"password:"}
			echos := []bool{true}
			if _otpEnable {
				questions = append(questions, "otp:")
				echos = append(echos, true)
			}

			answers, err := client("SSH server authentication", "", questions, echos)
			if err != nil {
				zap.L().With(
					zap.String(cnt.Module, "client(...)"),
					zap.String(cnt.RequestID, tc.Value(cnt.RequestID).(string)),
				).Error(err.Error())
				return nil, sftp.ErrSshFxFailure
			}

			// 執行 LDAP Bind 操作驗證 Account 與 Password 是否合法
			bindInput := &ldapMod.BindInput{
				Account:  conn.User(),
				Password: answers[0],
			}
			bindOutput, bindErr := ldapMod.Bind(tc, bindInput)
			if bindErr != nil {
				if e, ok := tkErr.IsError(bindErr); ok {
					switch e.Code() {
					case cnt.ModuleLDAPInvalidCredentialErrCode, cnt.ModuleLDAPUserIDNotFoundErrCode:
						return nil, sftp.ErrSSHFxPermissionDenied
					}
				}
				return nil, sftp.ErrSSHFxFailure
			}

			if _otpEnable {
				// 若密碼正確，則驗證 OTP 六碼
				mfaInput := &totpCom.MfaInput{
					Account:  conn.User(),
					UserID:   bindOutput.UserID,
					PassCode: answers[1],
				}
				totpHandler, err := totp.GetHandler(tc, mfaInput)
				if err != nil {
					zap.L().With(
						zap.String(cnt.Module, "totp.GetHandler(...)"),
						zap.String(cnt.RequestID, tc.Value(cnt.RequestID).(string)),
						zap.Any("input", mfaInput),
					).Error(err.Error())
					return nil, sftp.ErrSSHFxPermissionDenied
				}
				if !totpHandler.Validate() {
					zap.L().With(
						zap.String(cnt.Module, "totpHandler.Validate(...)"),
						zap.String(cnt.RequestID, tc.Value(cnt.RequestID).(string)),
						zap.Any("input", mfaInput),
					).Error(cnt.SFTPModuleOTPCodeIsIncorrectErrMsg)
					return nil, sftp.ErrSSHFxPermissionDenied
				}
			}

			permission := make(map[string]string)
			permission[cnt.CtxUserID] = bindOutput.UserID
			return &ssh.Permissions{
				Extensions: permission,
			}, nil
		},
		AuthLogCallback: func(conn ssh.ConnMetadata, method string, err error) {
			// 僅允許 method 為 keyboard-interactive 或 publickey 才需紀錄
			if method == "keyboard-interactive" || method == "publickey" {
				ctx := tracer.StartEntryContext(tracer.EmptyRequestID)
				var userID = ""
				// 利用 User Account 換取 User ID
				getUserIDInput := &authCom.GetUserIDInput{
					Account: conn.User(),
				}
				getUserIDOutput, getUserIDErr := auth.Use().GetUserID(ctx, getUserIDInput)
				if getUserIDErr != nil {
					if e, ok := tkErr.IsError(getUserIDErr); ok &&
						e.Code() == cnt.AuthUserNotFoundErrCode {
						getUserByExtraInput := &authCom.GetUserByExtraInput{
							Key:   "iservice.hostAccount",
							Value: conn.User(),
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
				if err == nil {
					params.SetAccessLoggerInfo(cnt.UserSFTPLogin)
				} else {
					params.Action.Message = err.Error()
					params.SetAccessLoggerInfo(cnt.UserSFTPLoginFailed)
				}

				params.Writer(mviper.GetString("filestorage.logger.access_log.sftp.filename"))
			}
		},
	}

	privateBytes, err := os.ReadFile(mviper.GetString("filestorage.sftp.host_key_path"))
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, " os.ReadFile(...)"),
			zap.String("name", mviper.GetString("filestorage.sftp.host_key_path")),
		).Error(err.Error())
		panic(err)
	}

	private, err := ssh.ParsePrivateKey(privateBytes)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, " ssh.ParsePrivateKey(...)"),
			zap.String("pemBytes", string(privateBytes)),
		).Error(err.Error())
		panic(err)
	}

	config.AddHostKey(private)

	_root_path = rootPath
	listener, err := net.Listen("tcp", mviper.GetString("filestorage.sftp.host"))
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, " net.Listen(...)"),
			zap.String("network", "tcp"),
			zap.String("network", mviper.GetString("filestorage.sftp.host")),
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

	for {
		nConn, err := listener.Accept()
		if err != nil {
			zap.L().With(
				zap.String(cnt.Module, " listener.Accept(...)"),
			).Error(err.Error())
			panic(err)
		}

		go acceptInboundConnection(nConn, config)
	}
}

func acceptInboundConnection(nConn net.Conn, config *ssh.ServerConfig) {
	conn, chans, reqs, err := ssh.NewServerConn(nConn, config)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "ssh.NewServerConn(...)"),
		).Error(err.Error())
		return
	}

	driver, err := newDriver(conn.Permissions.Extensions)
	if err != nil {
		return
	}

	go ssh.DiscardRequests(reqs)

	for newChannel := range chans {
		if newChannel.ChannelType() != "session" {
			newChannel.Reject(ssh.UnknownChannelType, "unknown channel type")
			continue
		}
		channel, requests, err := newChannel.Accept()
		if err != nil {
			zap.L().With(
				zap.String(cnt.Module, "newChannel.Accept()"),
			).Error(err.Error())
			panic(err)
		}

		go func(in <-chan *ssh.Request) {
			for req := range in {
				ok := false
				switch req.Type {
				case "subsystem":
					if string(req.Payload[4:]) == "sftp" {
						ok = true
					}
				}
				req.Reply(ok, nil)
			}
		}(requests)
		handler := sftp.Handlers{
			FileGet:  driver,
			FilePut:  driver,
			FileCmd:  driver,
			FileList: driver,
		}
		server := sftp.NewRequestServer(channel, handler)
		if err := server.Serve(); err != nil {
			if err != io.EOF {
				zap.L().With(
					zap.String(cnt.Module, "server.Serve()"),
				).Error(err.Error())
				panic(err)
			}
		}
		server.Close()
	}
}
