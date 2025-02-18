package ftp

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	"filestorage/logger"
	"io"
	"strings"
	"time"

	"goftp.io/server/v2"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type FTPGetFileRequest struct {
	Path   string
	Offset int64
	_      struct{}
}

func (driver *CustomizedDriver) GetFile(ctx *server.Context, path string, offset int64) (next int64, reader io.ReadCloser, err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = ctx.Sess.Data[cnt.CtxUserID].(string)
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "FTP: GetFile")
	ctx.Data[tracer.TracerContext] = tc
	defer f(tracer.Attributes{
		"userID":         userID,
		tracer.RequestID: requestID,
		"path":           &path,
		"offset":         &offset,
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
			SetAccessLoggerInfo(cnt.UserFTPGetFile).
			Writer(mviper.GetString("filestorage.logger.access_log.ftp.filename"))
	}()

	path, err = driver.rebuildProjectID(ctx, path)
	if err != nil {
		return
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "GetFile", md, FTPGetFileRequest{
		Path:   path,
		Offset: offset,
	}, nil)

	return driver.OriginDriver.GetFile(ctx, path, offset)
}
