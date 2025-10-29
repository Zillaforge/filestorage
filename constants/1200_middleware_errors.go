package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 12000000: config
	MidInternalServerErrorErrCode     = 12000000
	MIdInternalServerErrorErrMsg      = "internal server error"
	MidPermissionDeniedErrCode        = 12000001
	MidPermissionDeniedErrMsg         = "permission denied"
	MidUserHasBeenFrozenErrCode       = 12000002
	MidUserHasBeenFrozenErrMsg        = "the user has been frozen, please contact administrator"
	MidMembershipHasBeenFrozenErrCode = 12000003
	MidMembershipHasBeenFrozenErrMsg  = "the membership has been frozen, please contact tenant of admin"
	MidProjectNotFoundErrCode         = 12000004
	MidProjectNotFoundErrMsg          = "project (%s) not found"
	MidIncorrectFormatErrCode         = 12000005
	MidIncorrectFormatErrMsg          = "incorrect format of authentication"
)

var (
	// 12000000(internal server error)
	MidInternalServerErrorErr = tkErr.Error(MidInternalServerErrorErrCode, MIdInternalServerErrorErrMsg)
	// 12000001(permission denied)
	MidPermissionDeniedErr = tkErr.Error(MidPermissionDeniedErrCode, MidPermissionDeniedErrMsg)
	// 12000002(the user has been frozen, please contact administrator)
	MidUserHasBeenFrozenErr = tkErr.Error(MidUserHasBeenFrozenErrCode, MidUserHasBeenFrozenErrMsg)
	// 12000003(the membership has been frozen, please contact tenant of admin)
	MidMembershipHasBeenFrozenErr = tkErr.Error(MidMembershipHasBeenFrozenErrCode, MidMembershipHasBeenFrozenErrMsg)
	// 12000004(project (%s) not found)
	MidProjectNotFoundErr = tkErr.Error(MidProjectNotFoundErrCode, MidProjectNotFoundErrMsg)
	// 12000005(incorrect format of authentication)
	MidIncorrectFormatErr = tkErr.Error(MidIncorrectFormatErrCode, MidIncorrectFormatErrMsg)
)
