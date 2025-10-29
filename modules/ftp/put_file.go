package ftp

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	"filestorage/logger"
	"io"
	"strings"
	"time"

	"goftp.io/server/v2"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type FTPPutFileRequest struct {
	DestPath string
	Offset   int64
	_        struct{}
}

func (driver *CustomizedDriver) PutFile(ctx *server.Context, destPath string, data io.Reader, offset int64) (next int64, err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = ctx.Sess.Data[cnt.CtxUserID].(string)
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "FTP: PutFile")
	ctx.Data[tracer.TracerContext] = tc
	defer f(tracer.Attributes{
		"userID":         userID,
		tracer.RequestID: requestID,
		"destPath":       &destPath,
		"offset":         &offset,
		"error":          &err,
	})
	defer func() {
		params := logger.NewAccessParams()
		params.Meta.Latency = time.Since(startTime).String()
		params.Meta.Path = destPath
		params.SetTriggerType(logger.Manual).
			SetUserID(userID).
			SetProjectID(strings.SplitN(strings.TrimPrefix(destPath, "/"), "/", 2)[0]).
			SetRequestID(requestID).
			SetAccessLoggerInfo(cnt.UserFTPPutFile).
			Writer(mviper.GetString("filestorage.logger.access_log.ftp.filename"))
	}()

	// 檢查 Access Mode
	if driver.AccessMode == "ro" {
		return 0, tkErr.New(cnt.ModuleReadOnlyModeErr)
	}

	// update project map while put file
	err = getProjectMapByUser(ctx)
	if err != nil {
		return
	}

	destPath, err = driver.rebuildProjectID(ctx, destPath)
	if err != nil {
		return
	}
	err = driver.checkPermissions(ctx, cnt.FTPPutFile, destPath)
	if err != nil {
		return
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "PutFile", md, FTPPutFileRequest{
		DestPath: destPath,
		Offset:   offset,
	}, nil)

	return driver.OriginDriver.PutFile(ctx, destPath, data, offset)
}
