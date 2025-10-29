package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1100xxxx: cmd

	CMDInternalServerErrCode = 11000000
	CMDInternalServerErrMsg  = "internal server error"
)

var (
	// 1100xxxx: cmd

	// 11000000(internal server error)
	CMDInternalServerErr = tkErr.Error(CMDInternalServerErrCode, CMDInternalServerErrMsg)
)
