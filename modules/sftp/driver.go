package sftp

import (
	"context"
	auth "filestorage/authentication"
	authCom "filestorage/authentication/common"
	cnt "filestorage/constants"
	"filestorage/modules/acl"
	aclCore "filestorage/modules/acl/core"
	"filestorage/utility"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"go.uber.org/zap"
	cs "github.com/Zillaforge/cloudstorageclient/v2/cloudstorage"
	"github.com/Zillaforge/cloudstorageclient/v2/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/flatten"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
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
	RootPath        string
	ProjectExtraKey string
	AccessMode      string
	Metadata        map[string]string
	projectNameMap  map[string]string
	projectIDMap    map[string]string
	projectRoleMap  map[string]string

	lock sync.Mutex
	_    struct{}
}

type ListerAt []os.FileInfo

func (l ListerAt) ListAt(f []os.FileInfo, offset int64) (int, error) {
	if offset >= int64(len(l)) {
		return 0, io.EOF
	}

	if n := copy(f, l[offset:]); n < len(f) {
		return n, io.EOF
	} else {
		return n, nil
	}
}

func newDriver(permission map[string]string) (driver *CustomizedDriver, err error) {
	var (
		ctx = tracer.StartEntryContext(tkUtils.GenRequestID(""))
	)
	driver = &CustomizedDriver{
		RootPath:        _root_path,
		ProjectExtraKey: mviper.GetString("filestorage.scopes.project_extra_key"),
		AccessMode:      mviper.GetString("filestorage.scopes.access_mode"),
		Metadata:        permission,
	}

	err = driver.getProjectMapByUser(ctx)
	if err != nil {
		return
	}

	return
}

func (cd *CustomizedDriver) realPath(path string) string {
	paths := strings.Split(path, "/")
	return filepath.Join(append([]string{cd.RootPath}, paths...)...)
}

func (cd *CustomizedDriver) rebuildProjectID(path string) (rebuildPath string, err error) {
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
	pid, ok := cd.projectIDMap[pName]
	if !ok {
		err = tkErr.New(cnt.AuthPermissionDeniedErr)
		return
	}
	rebuildPath = strings.Replace(path, pName, pid, 1)

	return
}

func (cd *CustomizedDriver) getProjectMapByUser(ctx context.Context) (err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
		userID    = cd.Metadata[cnt.CtxUserID]
	)
	c, f := tracer.StartWithContext(ctx, fmt.Sprintf("SFTP getProjectMapByUser: %s", userID))
	defer f(tracer.Attributes{
		cnt.RequestID: requestID,
	})

	projectNameMap := make(map[string]string)
	projectIDMap := make(map[string]string)
	projectRoleMap := make(map[string]string)

	listMembershipsInput := &authCom.ListMembershipsInput{
		UserID: userID,
	}
	listMembershipsOutput, err := auth.Use().ListMembershipsByUser(c, listMembershipsInput)
	if err != nil {
		return err
	}
	for _, mInfo := range listMembershipsOutput.Memberships {
		flattenExtra, flattenErr := flatten.Flatten(mInfo.Extra, "", flatten.DotStyle)
		if flattenErr != nil {
			continue
		}
		if pName, ok := flattenExtra[cd.ProjectExtraKey]; ok {
			projectNameMap[mInfo.ProjectID] = pName.(string)
			projectIDMap[pName.(string)] = mInfo.ProjectID
		} else {
			projectNameMap[mInfo.ProjectID] = mInfo.ProjectID
			projectIDMap[mInfo.ProjectID] = mInfo.ProjectID
		}
		projectRoleMap[mInfo.ProjectID] = mInfo.TenantRole

		getProjectInput := &pb.CSProjectInput{
			ProjectID: mInfo.ProjectID,
		}
		getProjectOutput, err := cs.GetProject(getProjectInput, c)
		if err != nil {
			zap.L().With(
				zap.String(cnt.Module, "cs.GetProject(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getProjectInput),
			).Error(err.Error())
			return tkErr.New(cnt.ACLInternalServerErr)
		}

		if getProjectOutput.Blocked {
			projectRoleMap[mInfo.ProjectID] = cnt.Blocked.String()
		}

		if mInfo.Frozen {
			projectRoleMap[mInfo.ProjectID] = cnt.Frozen.String()
		}
	}

	cd.projectNameMap = projectNameMap
	cd.projectIDMap = projectIDMap
	cd.projectRoleMap = projectRoleMap

	return
}

func (cd *CustomizedDriver) checkPermissions(ctx context.Context, action cnt.Method, path string) (err error) {
	objectInfo := &ObjectInfo{}
	objectInfo.Parse(path)

	// refuse access from root, project and bucket layer
	switch objectInfo.Layer {
	case Root:
		return tkErr.New(cnt.SFTPModulePermissionDeniedInRootLayerErr, action)
	case Project:
		return tkErr.New(cnt.SFTPModulePermissionDeniedInProjectLayerErr, action)
	case Bucket:
		return tkErr.New(cnt.SFTPModulePermissionDeniedInBucketLayerErr, action)
	}

	if err = cd.checkProject(ctx, action, objectInfo); err != nil {
		return err
	}

	if err = cd.checkBucketACL(ctx, action, objectInfo); err != nil {
		return err
	}

	return nil
}

func (cd *CustomizedDriver) checkProject(ctx context.Context, action cnt.Method, objectInfo *ObjectInfo) (err error) {
	var (
		projectID   = objectInfo.ProjectID
		projectRole = cd.projectRoleMap[projectID]
	)

	aclHandler, err := acl.GetHandler(acl.SFTP, &aclCore.BaseHandler{
		Method: action,
		Role:   projectRole,
	})
	if err != nil {
		return
	}

	if err = aclHandler.CheckProject(ctx); err != nil {
		return err
	}

	return
}

func (cd *CustomizedDriver) checkBucketACL(ctx context.Context, action cnt.Method, objectInfo *ObjectInfo) (err error) {
	var (
		userID      = cd.Metadata[cnt.CtxUserID]
		projectID   = objectInfo.ProjectID
		projectRole = cd.projectRoleMap[projectID]
	)

	aclHandler, err := acl.GetHandler(acl.SFTP, &aclCore.BaseHandler{
		Method:     action,
		BucketName: objectInfo.BucketName,
		ProjectID:  projectID,
		UserID:     userID,
		Role:       projectRole,
	})
	if err != nil {
		return
	}

	if err = aclHandler.CheckRole(ctx); err == nil {
		return nil
	}

	if err = aclHandler.CheckBucketCreator(ctx); err == nil {
		return nil
	}

	if err = aclHandler.CheckBucket(ctx); err == nil {
		return nil
	}

	return err
}

func (cd *CustomizedDriver) isRootLayer(path string) bool {
	return path == "/"
}

func (cd *CustomizedDriver) isProjectLayer(layer Layer) bool {
	return layer == Project
}
