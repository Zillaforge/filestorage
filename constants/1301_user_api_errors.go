package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1301xxxx: User API

	UserAPIInternalServerErrCode = 13010000
	UserAPIInternalServerErrMsg  = "internal server error"
)

var (
	// 1301xxxx: User API

	// 13010000(internal server error)
	UserAPIInternalServerErr = tkErr.Error(UserAPIInternalServerErrCode, UserAPIInternalServerErrMsg)
)
