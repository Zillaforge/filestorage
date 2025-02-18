package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 9900xxxx: plugin

	PluginInternalServerErrCode      = 99000000
	PluginInternalServerErrMsg       = "internal server error"
	PluginVersionDoesNotMatchErrCode = 99000001
	PluginVersionDoesNotMatchErrMsg  = "%s plugin version does not match"
)

var (
	// 9900xxxx: plugin

	// 99000000(internal server error)
	PluginInternalServerErr = tkErr.Error(PluginInternalServerErrCode, PluginInternalServerErrMsg)
	// 99000001(plugin version does not match)
	PluginVersionDoesNotMatchErr = tkErr.Error(PluginVersionDoesNotMatchErrCode, PluginVersionDoesNotMatchErrMsg)
)
