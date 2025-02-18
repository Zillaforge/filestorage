package sftp

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	"filestorage/logger"
	"filestorage/modules/cfs"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/pkg/sftp"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type SFTPListDirRequest struct {
	Path           string
	IsProjectLayer bool
	_              struct{}
}

func (cd *CustomizedDriver) list(request *sftp.Request) (listerAt sftp.ListerAt, err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = cd.Metadata[cnt.CtxUserID]
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "SFTP: List")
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
			SetAccessLoggerInfo(cnt.UserSFTPList).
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
		if err = cd.checkBucketACL(tc, cnt.SFTPList, objectInfo); err != nil {
			return
		}
	}

	if isRootLayer {
		err = cd.getProjectMapByUser(tc)
		if err != nil {
			return
		}
	}

	realPath := cd.realPath(request.Filepath)
	directories, err := os.ReadDir(realPath)
	if err != nil {
		return nil, sftp.ErrSshFxFailure
	}
	var filteredFiles []fs.FileInfo
	for _, entry := range directories {
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}

		if (isProjectLayer && _system_buckets[info.Name()]) || _system_folders[info.Name()] {
			continue
		}

		filter := &filter{
			fileInfo:  info,
			projectID: objectInfo.ProjectID,
			driver:    cd,
		}
		if isRootLayer {
			if !filter.rootLayer(tc) {
				continue
			}

			newInfo := cfs.NewFileInfo(info)
			newInfo.ReplaceFileName(filter.projectName)
			info = newInfo
		}
		if isProjectLayer {
			if !filter.projectLayer(tc) {
				continue
			}
		}

		filteredFiles = append(filteredFiles, info)
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "List", md, SFTPListDirRequest{
		Path:           request.Filepath,
		IsProjectLayer: isProjectLayer,
	}, nil)

	return ListerAt(filteredFiles), nil
}
