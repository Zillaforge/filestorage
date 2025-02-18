package sftp

import "github.com/pkg/sftp"

func (cd *CustomizedDriver) Filelist(request *sftp.Request) (sftp.ListerAt, error) {
	switch request.Method {
	case "List":
		return cd.list(request)
	case "Stat":
		return cd.stat(request)
	default:
		return nil, sftp.ErrSshFxOpUnsupported
	}
}
