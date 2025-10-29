package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 13000000: Admin API
	AdminAPIInternalServerErrCode = 13000000
	AdminAPIInternalServerErrMsg  = "internal server error"
)

var (
	// 13000000(internal server error)
	AdminAPIInternalServerErr = tkErr.Error(AdminAPIInternalServerErrCode, AdminAPIInternalServerErrMsg)
)
