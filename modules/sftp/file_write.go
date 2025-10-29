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
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type SFTPFilewriteRequest struct {
	Path string
	_    struct{}
}

func (cd *CustomizedDriver) Filewrite(request *sftp.Request) (writerAt io.WriterAt, err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = cd.Metadata[cnt.CtxUserID]
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "SFTP: Filewrite")
	request.WithContext(tc)
	defer f(tracer.Attributes{
		"userID":         userID,
		tracer.RequestID: requestID,
		"path":           request.Filepath,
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
			SetAccessLoggerInfo(cnt.UserSFTPWriteFile).
			Writer(mviper.GetString("filestorage.logger.access_log.sftp.filename"))
	}()

	// 檢查 Access Mode
	if cd.AccessMode == "ro" {
		return nil, tkErr.New(cnt.ModuleReadOnlyModeErr)
	}

	// update project map while put file
	err = cd.getProjectMapByUser(tc)
	if err != nil {
		return
	}

	request.Filepath, err = cd.rebuildProjectID(request.Filepath)
	if err != nil {
		return
	}
	err = cd.checkPermissions(tc, cnt.SFTPFileWrite, request.Filepath)
	if err != nil {
		return
	}

	cd.lock.Lock()
	defer cd.lock.Unlock()

	realPath := cd.realPath(request.Filepath)
	stat, statErr := os.Stat(realPath)
	if os.IsNotExist(statErr) {
		if err := os.MkdirAll(filepath.Dir(realPath), 0755); err != nil {
			return nil, sftp.ErrSshFxFailure
		}
		file, err := os.Create(realPath)
		if err != nil {
			return nil, sftp.ErrSshFxFailure
		}
		// os.Chown(p, cd.User.Uid, cd.User.Gid)
		return file, nil
	}
	if statErr != nil {
		return nil, sftp.ErrSshFxFailure
	}
	if stat.IsDir() {
		return nil, sftp.ErrSshFxOpUnsupported
	}
	file, err := os.Create(realPath)
	if err != nil {
		return nil, sftp.ErrSshFxFailure
	}
	// os.Chown(p, fs.User.Uid, fs.User.Gid)

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "Filewrite", md, SFTPFilewriteRequest{
		Path: request.Filepath,
	}, nil)

	return file, nil
}
