package sftp

import (
	cnt "filestorage/constants"

	"github.com/pkg/sftp"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
)

func (cd *CustomizedDriver) Filecmd(request *sftp.Request) error {
	// 檢查 Access Mode
	if cd.AccessMode == "ro" {
		return tkErr.New(cnt.ModuleReadOnlyModeErr)
	}

	switch request.Method {
	case "Setstat":
		return cd.setStat(request)
	case "Rename":
		return cd.rename(request)
	case "Rmdir":
		return cd.rmdir(request)
	case "Mkdir":
		return cd.mkdir(request)
	case "Symlink":
		return cd.symlink(request)
	case "Remove":
		return cd.remove(request)
	default:
		return sftp.ErrSshFxOpUnsupported
	}
}
