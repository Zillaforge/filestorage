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

type SFTPStatRequest struct {
	Path string
	_    struct{}
}

func (cd *CustomizedDriver) stat(request *sftp.Request) (listerAt sftp.ListerAt, err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = cd.Metadata[cnt.CtxUserID]
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "SFTP: Stat")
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
			SetAccessLoggerInfo(cnt.UserSFTPStat).
			Writer(mviper.GetString("filestorage.logger.access_log.sftp.filename"))
	}()

	request.Filepath, err = cd.rebuildProjectID(request.Filepath)
	if err != nil {
		return
	}
	objectInfo := &ObjectInfo{}
	objectInfo.Parse(request.Filepath)
	isRootLayer := cd.isRootLayer(request.Filepath)
	isProjectLayer := cd.isProjectLayer(objectInfo.Layer)
	if !isRootLayer && !isProjectLayer {
		if err = cd.checkBucketACL(tc, cnt.SFTPStat, objectInfo); err != nil {
			return
		}
	}

	realPath := cd.realPath(request.Filepath)

	s, err := os.Stat(realPath)
	if os.IsNotExist(err) {
		return nil, sftp.ErrSshFxNoSuchFile
	} else if err != nil {
		return nil, sftp.ErrSshFxFailure
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "Stat", md, SFTPStatRequest{
		Path: path,
	}, nil)

	return ListerAt([]os.FileInfo{s}), nil
}
