package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1604xxxx: module(ACL)

	ACLInternalServerErrCode     = 16040000
	ACLInternalServerErrMsg      = "internal server error"
	ACLBucketNotFoundErrCode     = 16040001
	ACLBucketNotFoundErrMsg      = "bucket not found"
	ACLAccessDeniedErrCode       = 16040002
	ACLAccessDeniedErrMsg        = "access denied"
	ACLRoleIsInvalidErrCode      = 16040003
	ACLRoleIsInvalidErrMsg       = "role is invalid"
	ACLBucketACLNotFoundErrCode  = 16040004
	ACLBucketACLNotFoundErrMsg   = "bucket acl not found"
	ACLProjectNotFoundErrCode    = 16040005
	ACLProjectNotFoundErrMsg     = "project not found"
	ACLProviderNotSupportErrCode = 16040006
	ACLProviderNotSupportErrMsg  = "provider not support"
	ACLProjectBlockedErrCode     = 16040007
	ACLProjectBlockedErrMsg      = "project blocked"
	ACLProjectFrozenErrCode      = 16040008
	ACLProjectFrozenErrMsg       = "project frozen"
)

var (
	// 1604xxxx: module(ACL)

	// 16040000(internal server error)
	ACLInternalServerErr = tkErr.Error(ACLInternalServerErrCode, ACLInternalServerErrMsg)
	// 16040001(bucket not found)
	ACLBucketNotFoundErr = tkErr.Error(ACLBucketNotFoundErrCode, ACLBucketNotFoundErrMsg)
	// 16040002(access denied)
	ACLAccessDeniedErr = tkErr.Error(ACLAccessDeniedErrCode, ACLAccessDeniedErrMsg)
	// 16040003(role is invalid)
	ACLRoleIsInvalidErr = tkErr.Error(ACLRoleIsInvalidErrCode, ACLRoleIsInvalidErrMsg)
	// 16040004(bucket is invalid)
	ACLBucketACLNotFoundErr = tkErr.Error(ACLBucketACLNotFoundErrCode, ACLBucketACLNotFoundErrMsg)
	// 16040005(project not found)
	ACLProjectNotFoundErr = tkErr.Error(ACLProjectNotFoundErrCode, ACLProjectNotFoundErrMsg)
	// 16040006(provider not support)
	ACLProviderNotSupportErr = tkErr.Error(ACLProviderNotSupportErrCode, ACLProviderNotSupportErrMsg)
	// 16040007(project blocked)
	ACLProjectBlockedErr = tkErr.Error(ACLProjectBlockedErrCode, ACLProjectBlockedErrMsg)
	// 16040008(project frozen)
	ACLProjectFrozenErr = tkErr.Error(ACLProjectFrozenErrCode, ACLProjectFrozenErrMsg)
)
