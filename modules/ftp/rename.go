package ftp

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	"filestorage/logger"
	"strings"
	"time"

	"goftp.io/server/v2"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type FTPRenameRequest struct {
	FromPath string
	ToPath   string
	_        struct{}
}

func (driver *CustomizedDriver) Rename(ctx *server.Context, fromPath string, toPath string) (err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = ctx.Sess.Data[cnt.CtxUserID].(string)
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "FTP: Rename")
	ctx.Data[tracer.TracerContext] = tc
	defer f(tracer.Attributes{
		"userID":         userID,
		tracer.RequestID: requestID,
		"fromPath":       &fromPath,
		"toPath":         &toPath,
		"error":          &err,
	})
	defer func() {
		params := logger.NewAccessParams()
		params.Meta.Latency = time.Since(startTime).String()
		params.Meta.Path = fromPath
		params.SetTriggerType(logger.Manual).
			SetUserID(userID).
			SetProjectID(strings.SplitN(strings.TrimPrefix(fromPath, "/"), "/", 2)[0]).
			SetRequestID(requestID).
			SetAccessLoggerInfo(cnt.UserFTPRename).
			Writer(mviper.GetString("filestorage.logger.access_log.ftp.filename"))
	}()

	// 檢查 Access Mode
	if driver.AccessMode == "ro" {
		return tkErr.New(cnt.ModuleReadOnlyModeErr)
	}

	// update project map while put file
	err = getProjectMapByUser(ctx)
	if err != nil {
		return
	}

	fromPath, err = driver.rebuildProjectID(ctx, fromPath)
	if err != nil {
		return
	}
	err = driver.checkPermissions(ctx, cnt.FTPRename, fromPath)
	if err != nil {
		return
	}

	toPath, err = driver.rebuildProjectID(ctx, toPath)
	if err != nil {
		return
	}
	err = driver.checkPermissions(ctx, cnt.FTPRename, toPath)
	if err != nil {
		return
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "Rename", md, FTPRenameRequest{
		FromPath: fromPath,
		ToPath:   toPath,
	}, nil)

	return driver.OriginDriver.Rename(ctx, fromPath, toPath)
}
