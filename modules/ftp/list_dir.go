package ftp

import (
	cnt "filestorage/constants"
	"filestorage/eventpublish"
	"filestorage/logger"
	"filestorage/modules/cfs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"goftp.io/server/v2"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type FTPListDirRequest struct {
	Path           string
	IsProjectLayer bool
	_              struct{}
}

func (driver *CustomizedDriver) ListDir(ctx *server.Context, path string, callback func(os.FileInfo) error) (err error) {
	var (
		requestID = tkUtils.GenRequestID("")
		startTime = time.Now()
		userID    = ctx.Sess.Data[cnt.CtxUserID].(string)
	)
	tc, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), "FTP: ListDir")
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
			SetAccessLoggerInfo(cnt.UserFTPListDir).
			Writer(mviper.GetString("filestorage.logger.access_log.ftp.filename"))
	}()

	path, err = driver.rebuildProjectID(ctx, path)
	if err != nil {
		return
	}

	realPath := driver.realPath(path)

	objectInfo := &ObjectInfo{}
	objectInfo.Parse(path)
	isRootLayer := driver.isRootLayer(path)
	isProjectLayer := driver.isProjectLayer(objectInfo.Layer)
	if !isRootLayer && !isProjectLayer {
		if err = driver.checkBucketACL(ctx, cnt.FTPListDir, objectInfo); err != nil {
			return
		}
	}

	// update projectMap info
	if isRootLayer {
		err = getProjectMapByUser(ctx)
		if err != nil {
			return
		}
	}

	// 發送 event
	md := map[string]string{}
	md[tracer.RequestID] = requestID
	eventpublish.GetBus().Publish(cnt.ReconcileKey, "ListDir", md, FTPListDirRequest{
		Path:           path,
		IsProjectLayer: isProjectLayer,
	}, nil)

	return filepath.Walk(realPath, func(f string, info os.FileInfo, err error) error {
		var (
			funcName = "filepath.Walk"
			rPath    = ""
		)
		_, ff := tracer.StartWithContext(tc, funcName)
		defer ff(tracer.Attributes{
			"f":     f,
			"error": &err,
		})

		if err != nil {
			return err
		}
		rPath, _ = filepath.Rel(realPath, f)
		if rPath == info.Name() {
			defer skipDir(info)

			// filter system folders
			if (isProjectLayer && _system_buckets[info.Name()]) || _system_folders[info.Name()] {
				// return nil to continue the traversal of folders
				return nil
			}

			filter := &filter{
				fileInfo:  info,
				projectID: objectInfo.ProjectID,
				driver:    driver,
			}

			if isRootLayer {
				if !filter.rootLayer(ctx) {
					// return nil to continue the traversal of folders
					return nil
				}

				newInfo := cfs.NewFileInfo(info)
				newInfo.ReplaceFileName(filter.projectName)
				info = newInfo
			}

			if isProjectLayer {
				if !filter.projectLayer(ctx) {
					// return nil to continue the traversal of folders
					return nil
				}
			}

			err = callback(info)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func skipDir(info os.FileInfo) (err error) {
	if info.IsDir() {
		return filepath.SkipDir
	}
	return nil
}
