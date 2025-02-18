package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1102xxxx: server

	ServerInternalServerErrCode = 11020000
	ServerInternalServerErrMsg  = "internal server error"
)

var (
	// 1102xxxx: server

	// 11020000(internal server error)
	ServerInternalServerErr = tkErr.Error(ServerInternalServerErrCode, ServerInternalServerErrMsg)
)
