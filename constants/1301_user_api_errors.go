package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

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
