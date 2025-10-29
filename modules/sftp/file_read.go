package sftp

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	"filestorage/logger"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type SFTPFilereadRequest struct {
	Name string
	_    struct{}
}

func (cd *CustomizedDriver) Fileread(request *sftp.Request) (readerAt io.ReaderAt, err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = cd.Metadata[cnt.CtxUserID]
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "SFTP: Fileread")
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
			SetAccessLoggerInfo(cnt.UserSFTPReadFile).
			Writer(mviper.GetString("filestorage.logger.access_log.sftp.filename"))
	}()

	request.Filepath, err = cd.rebuildProjectID(request.Filepath)
	if err != nil {
		return
	}
	realPath := cd.realPath(request.Filepath)

	cd.lock.Lock()
	defer cd.lock.Unlock()

	if _, err := os.Stat(realPath); os.IsNotExist(err) {
		return nil, sftp.ErrSshFxNoSuchFile
	}
	file, err := os.Open(realPath)
	if err != nil {
		return nil, sftp.ErrSshFxFailure
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "Fileread", md, SFTPFilereadRequest{
		Name: path,
	}, nil)

	return file, nil
}
