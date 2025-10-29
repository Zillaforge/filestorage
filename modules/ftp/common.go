package ftp

import (
	"context"
	cnt "filestorage/constants"
	"filestorage/modules/acl"
	aclCore "filestorage/modules/acl/core"
	"fmt"
	"path/filepath"
	"strings"

	"goftp.io/server/v2"
	"goftp.io/server/v2/driver/file"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
)

type Layer string

const (
	Root    Layer = "root"
	Project Layer = "project"
	Bucket  Layer = "bucket"
	Work    Layer = "work"
)

type ObjectInfo struct {
	Layer      Layer
	ProjectID  string
	BucketName string
	ObjectPath string
}

func (info *ObjectInfo) Parse(path string) {
	if path == "/" {
		info.Layer = Root
		return
	}

	p := strings.TrimPrefix(path, "/")
	pathSlice := strings.Split(p, "/")
	switch len(pathSlice) {
	case 1:
		info.Layer = Project
		info.ProjectID = pathSlice[0]
	case 2:
		info.Layer = Bucket
		info.ProjectID = pathSlice[0]
		info.BucketName = pathSlice[1]
	default:
		info.Layer = Work
		info.ProjectID = pathSlice[0]
		info.BucketName = pathSlice[1]
		info.ObjectPath = filepath.Join(pathSlice[2:]...)
	}
}

type CustomizedDriver struct {
	RootPath     string
	AccessMode   string
	OriginDriver file.Driver

	_ struct{}
}

func (driver *CustomizedDriver) realPath(path string) string {
	paths := strings.Split(path, "/")
	return filepath.Join(append([]string{driver.RootPath}, paths...)...)
}

func (driver *CustomizedDriver) rebuildProjectID(ctx *server.Context, path string) (rebuildPath string, err error) {
	if !strings.HasPrefix(path, "/") {
		err = fmt.Errorf("invalid path")
		return
	}

	if path == "/" {
		rebuildPath = path
		return
	}

	paths := strings.Split(path, "/")
	pName := paths[1]
	pid, ok := ctx.Sess.Data[cnt.CtxProjectIDMap].(map[string]string)[pName]
	if !ok {
		err = tkErr.New(cnt.AuthPermissionDeniedErr)
		return
	}
	rebuildPath = strings.Replace(path, pName, pid, 1)

	return
}

func (driver *CustomizedDriver) checkPermissions(ctx *server.Context, action cnt.Method, path string) (err error) {
	objectInfo := &ObjectInfo{}
	objectInfo.Parse(path)

	switch objectInfo.Layer {
	case Root:
		return tkErr.New(cnt.FTPModulePermissionDeniedInRootLayerErr, action)
	case Project:
		return tkErr.New(cnt.FTPModulePermissionDeniedInProjectLayerErr, action)
	case Bucket:
		return tkErr.New(cnt.FTPModulePermissionDeniedInBucketLayerErr, action)
	}

	if err = driver.checkProject(ctx, action, objectInfo); err != nil {
		return err
	}

	if err = driver.checkBucketACL(ctx, action, objectInfo); err != nil {
		return err
	}

	return nil
}

func (driver *CustomizedDriver) checkProject(ctx *server.Context, action cnt.Method, objectInfo *ObjectInfo) (err error) {
	var (
		tc          = ctx.Data[tracer.TracerContext].(context.Context)
		projectID   = objectInfo.ProjectID
		projectRole = ctx.Sess.Data[cnt.CtxProjectRoleMap].(map[string]string)[projectID]
	)

	aclHandler, err := acl.GetHandler(acl.FTP, &aclCore.BaseHandler{
		Method: action,
		Role:   projectRole,
	})
	if err != nil {
		return
	}

	if err = aclHandler.CheckProject(tc); err != nil {
		return err
	}

	return
}

func (driver *CustomizedDriver) checkBucketACL(ctx *server.Context, action cnt.Method, objectInfo *ObjectInfo) (err error) {
	var (
		tc          = ctx.Data[tracer.TracerContext].(context.Context)
		userID      = ctx.Sess.Data[cnt.CtxUserID].(string)
		projectID   = objectInfo.ProjectID
		projectRole = ctx.Sess.Data[cnt.CtxProjectRoleMap].(map[string]string)[projectID]
	)

	aclHandler, err := acl.GetHandler(acl.FTP, &aclCore.BaseHandler{
		Method:     action,
		BucketName: objectInfo.BucketName,
		ProjectID:  projectID,
		UserID:     userID,
		Role:       projectRole,
	})
	if err != nil {
		return
	}

	if err = aclHandler.CheckRole(tc); err == nil {
		return nil
	}

	if err = aclHandler.CheckBucketCreator(tc); err == nil {
		return nil
	}

	if err = aclHandler.CheckBucket(tc); err == nil {
		return nil
	}

	return err
}

func (driver *CustomizedDriver) isRootLayer(path string) bool {
	return path == "/"
}

func (driver *CustomizedDriver) isProjectLayer(layer Layer) bool {
	return layer == Project
}

type otpAuth struct {
	password string
	otpCode  string
}

func (a *otpAuth) Parse(input string) {
	// if length of pwd less than 6, give empty Password
	pwdLen := len(input)
	if pwdLen >= 6 {
		a.password = input[:pwdLen-6]
		a.otpCode = input[pwdLen-6:]
	}
}
