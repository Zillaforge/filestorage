package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1601xxxx: ftp module

	FTPModuleInternalServerErrCode                 = 16010000
	FTPModuleInternalServerErrMsg                  = "internal server error"
	FTPModulePermissionDeniedInProjectLayerErrCode = 16010001
	FTPModulePermissionDeniedInProjectLayerErrMsg  = "permission denied, invalid action %s in project layer"
	FTPModulePermissionDeniedInBucketLayerErrCode  = 16010002
	FTPModulePermissionDeniedInBucketLayerErrMsg   = "permission denied, invalid action %s in bucket layer"
	FTPModulePermissionDeniedInRootLayerErrCode    = 16010003
	FTPModulePermissionDeniedInRootLayerErrMsg     = "permission denied, invalid action %s in root layer"
	FTPModuleOTPCodeIsIncorrectErrCode             = 16020004
	FTPModuleOTPCodeIsIncorrectErrMsg              = "OTP code is incorrect"
)

var (
	// 1601xxxx: ftp module

	// 16010000(internal server error)
	FTPModuleInternalServerErr = tkErr.Error(FTPModuleInternalServerErrCode, FTPModuleInternalServerErrMsg)
	// 16010001(permission denied in project layer)
	FTPModulePermissionDeniedInProjectLayerErr = tkErr.Error(FTPModulePermissionDeniedInProjectLayerErrCode, FTPModulePermissionDeniedInProjectLayerErrMsg)
	// 16010002(permission denied in bucket layer)
	FTPModulePermissionDeniedInBucketLayerErr = tkErr.Error(FTPModulePermissionDeniedInBucketLayerErrCode, FTPModulePermissionDeniedInBucketLayerErrMsg)
	// 16010003(permission denied in root layer)
	FTPModulePermissionDeniedInRootLayerErr = tkErr.Error(FTPModulePermissionDeniedInRootLayerErrCode, FTPModulePermissionDeniedInRootLayerErrMsg)
	// 16020004(OTP code is incorrect)
	FTPModuleOTPCodeIsIncorrectErr = tkErr.Error(FTPModuleOTPCodeIsIncorrectErrCode, FTPModuleOTPCodeIsIncorrectErrMsg)
)
