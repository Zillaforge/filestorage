package ftp

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	"filestorage/logger"
	"strings"
	"time"

	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
	"goftp.io/server/v2"
)

type FTPDeleteDirRequest struct {
	Path string
	_    struct{}
}

func (driver *CustomizedDriver) DeleteDir(ctx *server.Context, path string) (err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = ctx.Sess.Data[cnt.CtxUserID].(string)
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "FTP DeleteDir")
	ctx.Data[tracer.TracerContext] = tc
	defer f(tracer.Attributes{
		"userID":         userID,
		tracer.RequestID: requestID,
		"path":           &path,
		"error":          &err,
	})
	defer func() {
		params := logger.NewAccessParams()
		params.Meta.Latency = time.Since(startTime).String()
		params.Meta.Path = path
		params.SetTriggerType(logger.Manual).
			SetUserID(userID).
			SetProjectID(strings.SplitN(strings.TrimPrefix(path, "/"), "/", 2)[0]).
			SetRequestID(requestID).
			SetAccessLoggerInfo(cnt.UserFTPDeleteDir).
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

	path, err = driver.rebuildProjectID(ctx, path)
	if err != nil {
		return
	}
	err = driver.checkPermissions(ctx, cnt.FTPDeleteDir, path)
	if err != nil {
		return
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "DeleteDir", md, FTPDeleteDirRequest{
		Path: path,
	}, nil)

	return driver.OriginDriver.DeleteDir(ctx, path)
}
