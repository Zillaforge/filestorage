package sftp

import (
	cnt "filestorage/constants"
	"filestorage/modules/acl/core"
)

type Handler struct {
	*core.BaseHandler
}

type Method string

var (
	_writeMethod = map[cnt.Method]bool{
		cnt.SFTPFileWrite: true,
		cnt.SFTPMkdir:     true,
		cnt.SFTPRemove:    true,
		cnt.SFTPRename:    true,
		cnt.SFTPRMDir:     true,
		cnt.SFTPSetStat:   true,
		cnt.SFTPSymLink:   true,
	}

	_readMethod = map[cnt.Method]bool{
		cnt.SFTPFileRead: true,
		cnt.SFTPList:     true,
		cnt.SFTPStat:     true,
	}
)

func (h *Handler) getPermissionType() (permissionType core.BucketACLPermissionType) {
	if _, ok := _readMethod[h.Method]; ok {
		permissionType = core.Read
	} else if _, ok := _writeMethod[h.Method]; ok {
		permissionType = core.Write
	}

	return
}

func getAllowMethodMap(permissions []string) (allowMethodMap map[cnt.Method]bool) {
	allowMethodMap = make(map[cnt.Method]bool)
	for _, permission := range permissions {
		switch permission {
		case "read":
			copyMap(_readMethod, allowMethodMap)
		case "write":
			copyMap(_writeMethod, allowMethodMap)
		case "full_control":
			copyMap(_readMethod, allowMethodMap)
			copyMap(_writeMethod, allowMethodMap)
		default:
			// 若 Permission 為不合法的值，則進入迴圈下一筆
			continue
		}
	}

	return
}

func copyMap(src map[cnt.Method]bool, dst map[cnt.Method]bool) {
	for key, value := range src {
		dst[key] = value
	}
}
