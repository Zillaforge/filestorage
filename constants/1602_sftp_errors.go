package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1602xxxx: sftp module

	SFTPModuleInternalServerErrCode                 = 16020000
	SFTPModuleInternalServerErrMsg                  = "internal server error"
	SFTPModulePermissionDeniedInProjectLayerErrCode = 16020001
	SFTPModulePermissionDeniedInProjectLayerErrMsg  = "permission denied, invalid action %s in project layer"
	SFTPModulePermissionDeniedInBucketLayerErrCode  = 16020002
	SFTPModulePermissionDeniedInBucketLayerErrMsg   = "permission denied, invalid action %s in bucket layer"
	SFTPModulePermissionDeniedInRootLayerErrCode    = 16020003
	SFTPModulePermissionDeniedInRootLayerErrMsg     = "permission denied, invalid action %s in root layer"
	SFTPModuleOTPCodeIsIncorrectErrCode             = 16020004
	SFTPModuleOTPCodeIsIncorrectErrMsg              = "OTP code is incorrect"
)

var (
	// 1602xxxx: sftp module

	// 16020000(internal server error)
	SFTPModuleInternalServerErr = tkErr.Error(SFTPModuleInternalServerErrCode, SFTPModuleInternalServerErrMsg)
	// 16020001(permission denied in project layer)
	SFTPModulePermissionDeniedInProjectLayerErr = tkErr.Error(SFTPModulePermissionDeniedInProjectLayerErrCode, SFTPModulePermissionDeniedInProjectLayerErrMsg)
	// 16020002(permission denied in bucket layer)
	SFTPModulePermissionDeniedInBucketLayerErr = tkErr.Error(SFTPModulePermissionDeniedInBucketLayerErrCode, SFTPModulePermissionDeniedInBucketLayerErrMsg)
	// 16020003(permission denied in root layer)
	SFTPModulePermissionDeniedInRootLayerErr = tkErr.Error(SFTPModulePermissionDeniedInRootLayerErrCode, SFTPModulePermissionDeniedInRootLayerErrMsg)
	// 16020004(OTP code is incorrect)
	SFTPModuleOTPCodeIsIncorrectErr = tkErr.Error(SFTPModuleOTPCodeIsIncorrectErrCode, SFTPModuleOTPCodeIsIncorrectErrMsg)
)
