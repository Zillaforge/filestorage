package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1600xxxx: module

	ModuleInternalServerErrCode = 16000000
	ModuleInternalServerErrMsg  = "internal server error"
	ModuleReadOnlyModeErrCode   = 16000001
	ModuleReadOnlyModeErrMsg    = "filestorgae is currently in read-only mode"
)

var (
	// 1600xxxx: module

	// 16000000(internal server error)
	ModuleInternalServerErr = tkErr.Error(ModuleInternalServerErrCode, ModuleInternalServerErrMsg)
	// 16000001(filestorgae is currently in read-only mode)
	ModuleReadOnlyModeErr = tkErr.Error(ModuleReadOnlyModeErrCode, ModuleReadOnlyModeErrMsg)
)
