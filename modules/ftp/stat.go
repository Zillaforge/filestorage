package ftp

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	"filestorage/logger"
	"os"
	"strings"
	"time"

	"goftp.io/server/v2"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type FTPStatRequest struct {
	Path string
	_    struct{}
}

func (driver *CustomizedDriver) Stat(ctx *server.Context, path string) (info os.FileInfo, err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = ctx.Sess.Data[cnt.CtxUserID].(string)
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "FTP: Stat")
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
			SetAccessLoggerInfo(cnt.UserFTPStat).
			Writer(mviper.GetString("filestorage.logger.access_log.ftp.filename"))
	}()

	path, err = driver.rebuildProjectID(ctx, path)
	if err != nil {
		return
	}
	objectInfo := &ObjectInfo{}
	objectInfo.Parse(path)
	isRootLayer := driver.isRootLayer(path)
	isProjectLayer := driver.isProjectLayer(objectInfo.Layer)
	if !isRootLayer && !isProjectLayer {
		if err = driver.checkBucketACL(ctx, cnt.FTPListDir, objectInfo); err != nil {
			return
		}
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "Stat", md, FTPStatRequest{
		Path: path,
	}, nil)

	return driver.OriginDriver.Stat(ctx, path)
}
