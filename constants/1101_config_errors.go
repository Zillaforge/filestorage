package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 11010000: config
	ReadConfigFailedErrCode        = 11010000
	ReadConfigFailedErrMsg         = "config read failed"
	ConfigVersionMustBeSameErrCode = 11010001
	ConfigVersionMustBeSameErrMsg  = "config version must be same with service"
)

var (
	// 11010000: config

	// 11010000(config read failed)
	ReadConfigFailedErr = tkErr.Error(ReadConfigFailedErrCode, ReadConfigFailedErrMsg)
	// 11010001(config version must be same with service)
	ConfigVersionMustBeSameErr = tkErr.Error(ConfigVersionMustBeSameErrCode, ConfigVersionMustBeSameErrMsg)
)
