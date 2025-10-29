package core

import (
	"context"
	cnt "filestorage/constants"

	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

const (
	_read        = "read"
	_write       = "write"
	_fullControl = "full_control"
)

type CheckRoleInput struct {
	Role           string
	PermissionType BucketACLPermissionType
}

func CheckRole(ctx context.Context, input *CheckRoleInput) (err error) {
	_, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})
	var permissions []string
	switch input.Role {
	case cnt.TenantAdmin.String():
		// 將 filestorage.bucket_acls.tenant_admin 設定的 Bucket ACLs 進行轉換與去重複，並儲存在 permissions 變數中
		permissions = mviper.GetStringSlice("filestorage.role_acls.tenant_admin")
	case cnt.TenantOwner.String():
		// 將 filestorage.bucket_acls.tenant_owner 設定的 Bucket ACLs 進行轉換與去重複，並儲存在 permissions 變數中
		permissions = mviper.GetStringSlice("filestorage.role_acls.tenant_owner")
	case cnt.TenantMember.String(), cnt.Blocked.String(), cnt.Frozen.String():
		// give empty permissions, this will return error after !checkPermissionType
		permissions = []string{}
	default:
		return tkErr.New(cnt.ACLRoleIsInvalidErr)
	}

	if !checkPermissionType(permissions, input.PermissionType) {
		return tkErr.New(cnt.ACLAccessDeniedErr)
	}

	return
}

func checkPermissionType(permissions []string, permissionType BucketACLPermissionType) (isValid bool) {
	for _, permission := range permissions {
		switch permission {
		case _read:
			isValid = permissionType == Read
		case _write:
			isValid = permissionType == Write
		case _fullControl:
			isValid = true
		default:
			// 若 Permission 為不合法的值，則進入迴圈下一筆
			continue
		}

		if isValid {
			break
		}
	}

	return
}
