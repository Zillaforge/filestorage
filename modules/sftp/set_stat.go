package sftp

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	"filestorage/logger"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type SFTPSetStatRequest struct {
	Name string
	Mode fs.FileMode
	_    struct{}
}

func (cd *CustomizedDriver) setStat(request *sftp.Request) (err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = cd.Metadata[cnt.CtxUserID]
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "SFTP: SetStat")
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
			SetAccessLoggerInfo(cnt.UserSFTPSetStat).
			Writer(mviper.GetString("filestorage.logger.access_log.sftp.filename"))
	}()

	request.Filepath, err = cd.rebuildProjectID(request.Filepath)
	if err != nil {
		return
	}
	err = cd.checkPermissions(tc, cnt.SFTPSetStat, request.Filepath)
	if err != nil {
		return
	}

	realPath := cd.realPath(request.Filepath)
	var mode os.FileMode = 0644
	if request.Attributes().FileMode().Perm() != 0000 {
		mode = request.Attributes().FileMode().Perm()
	}
	if request.Attributes().FileMode().IsDir() {
		mode = 0755
	}
	if err := os.Chmod(realPath, mode); err != nil {
		return sftp.ErrSshFxFailure
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "SetStat", md, SFTPSetStatRequest{
		Name: path,
		Mode: mode,
	}, nil)

	return nil
}
