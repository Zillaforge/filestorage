package acl

import (
	cnt "filestorage/constants"
	"filestorage/modules/acl/core"
	"filestorage/modules/acl/ftp"
	"filestorage/modules/acl/sftp"

	tkErr "pegasus-cloud.com/aes/toolkits/errors"
)

var (
	FTP  = "ftp"
	SFTP = "sftp"
)

func GetHandler(storageType string, handler *core.BaseHandler) (inf ACLInf, err error) {
	switch storageType {
	case FTP:
		inf = &ftp.Handler{
			BaseHandler: handler,
		}
	case SFTP:
		inf = &sftp.Handler{
			BaseHandler: handler,
		}
	default:
		err = tkErr.New(cnt.ACLProviderNotSupportErr)
	}

	return
}
