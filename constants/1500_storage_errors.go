package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1500xxxx: storage
	StorageInternalServerErrCode = 15000000
	StorageInternalServerErrMsg  = "internal server error"
)

var (
	// 1500xxxx: storage

	// 15000000(internal server error)
	StorageInternalServerErr = tkErr.Error(StorageInternalServerErrCode, StorageInternalServerErrMsg)
)
