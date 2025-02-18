package ftp

import (
	cnt "filestorage/constants"
	"os"

	"goftp.io/server/v2"
)

type filter struct {
	fileInfo    os.FileInfo
	projectID   string
	projectName string

	driver *CustomizedDriver
}

func (f *filter) rootLayer(ctx *server.Context) (isValid bool) {
	projectName, ok := ctx.Sess.Data[cnt.CtxProjectNameMap].(map[string]string)[f.fileInfo.Name()]
	if !ok {
		return false
	}
	f.projectName = projectName

	return true
}

func (f *filter) projectLayer(ctx *server.Context) (isValid bool) {
	if !f.fileInfo.IsDir() {
		return false
	}
	bucketInfo := &ObjectInfo{
		Layer:      Bucket,
		ProjectID:  f.projectID,
		BucketName: f.fileInfo.Name(),
	}
	if err := f.driver.checkBucketACL(ctx, cnt.FTPListDir, bucketInfo); err != nil {
		return false
	}

	return true
}
