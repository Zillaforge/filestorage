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
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type SFTPRemoveDirRequest struct {
	Path string
	_    struct{}
}

func (cd *CustomizedDriver) rmdir(request *sftp.Request) (err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = cd.Metadata[cnt.CtxUserID]
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "SFTP: RMDir")
	request.WithContext(tc)
	path := filepath.Join(cd.RootPath, request.Filepath)
	defer f(tracer.Attributes{
		"userID":         userID,
		tracer.RequestID: requestID,
		"path":           path,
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
			SetAccessLoggerInfo(cnt.UserSFTPRmDir).
			Writer(mviper.GetString("filestorage.logger.access_log.sftp.filename"))
	}()

	// update project map while put file
	err = cd.getProjectMapByUser(tc)
	if err != nil {
		return
	}

	request.Filepath, err = cd.rebuildProjectID(request.Filepath)
	if err != nil {
		return
	}
	err = cd.checkPermissions(tc, cnt.SFTPRMDir, request.Filepath)
	if err != nil {
		return
	}

	realPath := cd.realPath(request.Filepath)
	if err := os.RemoveAll(realPath); err != nil {
		return sftp.ErrSshFxFailure
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "RMDir", md, SFTPRemoveDirRequest{
		Path: path,
	}, nil)

	return sftp.ErrSshFxOk
}
