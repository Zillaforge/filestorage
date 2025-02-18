package sftp

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	"filestorage/logger"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type SFTPSymLinkRequest struct {
	OldName string
	NewName string
	_       struct{}
}

func (cd *CustomizedDriver) symlink(request *sftp.Request) (err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = cd.Metadata[cnt.CtxUserID]
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "SFTP: Symlink")
	request.WithContext(tc)
	fromPath := filepath.Join(cd.RootPath, request.Filepath)
	toPath := filepath.Join(cd.RootPath, request.Target)
	defer f(tracer.Attributes{
		"userID":         userID,
		tracer.RequestID: requestID,
		"fromPath":       fromPath,
		"toPath":         toPath,
		"error":          &err,
	})
	defer func() {
		params := logger.NewAccessParams()
		params.Meta.Latency = time.Since(startTime).String()
		params.Meta.Path = request.Filepath
		params.SetTriggerType(logger.Manual).
			SetUserID(userID).
			SetProjectID(strings.SplitN(strings.TrimPrefix(request.Filepath, "/"), "/", 2)[0]).
			SetRequestID(requestID).
			SetAccessLoggerInfo(cnt.UserSFTPSymlink).
			Writer(mviper.GetString("filestorage.logger.access_log.sftp.filename"))
	}()

	request.Filepath, err = cd.rebuildProjectID(request.Filepath)
	if err != nil {
		return
	}
	err = cd.checkPermissions(tc, cnt.SFTPSymLink, request.Filepath)
	if err != nil {
		return
	}

	request.Target, err = cd.rebuildProjectID(request.Target)
	if err != nil {
		return
	}
	err = cd.checkPermissions(tc, cnt.SFTPSymLink, request.Target)
	if err != nil {
		return
	}

	realFromPath := cd.realPath(request.Filepath)
	realToPath := cd.realPath(request.Target)
	if err := os.Symlink(realFromPath, realToPath); err != nil {
		return sftp.ErrSshFxFailure
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "Symlink", md, SFTPSymLinkRequest{
		OldName: fromPath,
		NewName: toPath,
	}, nil)

	return nil
}
