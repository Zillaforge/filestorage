package sftp

import (
	"context"
	cnt "filestorage/constants"
	"io/fs"
)

type filter struct {
	fileInfo    fs.FileInfo
	projectID   string
	projectName string

	driver *CustomizedDriver
}

func (f *filter) rootLayer(ctx context.Context) (isValid bool) {
	projectName, ok := f.driver.projectNameMap[f.fileInfo.Name()]
	if !ok {
		return false
	}
	f.projectName = projectName

	return true
}

func (f *filter) projectLayer(ctx context.Context) (isValid bool) {
	if !f.fileInfo.IsDir() {
		return false
	}
	bucketInfo := &ObjectInfo{
		Layer:      Bucket,
		ProjectID:  f.projectID,
		BucketName: f.fileInfo.Name(),
	}
	if err := f.driver.checkBucketACL(ctx, cnt.SFTPList, bucketInfo); err != nil {
		return false
	}

	return true
}
