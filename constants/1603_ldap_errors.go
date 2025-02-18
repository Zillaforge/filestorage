package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1603xxxx: ldap
	ModuleLDAPInternalServerErrCode    = 16030000
	ModuleLDAPInternalServerErrMsg     = "internal server error"
	ModuleLDAPInvalidCredentialErrCode = 16030001
	ModuleLDAPInvalidCredentialErrMsg  = "invalid credential: %s"
	ModuleLDAPUserIDNotFoundErrCode    = 16030002
	ModuleLDAPUserIDNotFoundErrMsg     = "user id not found: %s"
	ModuleLDAPUserHasBeenFrozenErrCode = 16030003
	ModuleLDAPUserHasBeenFrozenErrMsg  = "user has been frozen"
	ModuleLDAPUserNotFoundErrCode      = 16030004
	ModuleLDAPUserNotFoundErrMsg       = "user not found"
)

var (
	// 1603xxxx: ldap

	// 16030000(internal server error)
	ModuleLDAPInternalServerErr = tkErr.Error(ModuleLDAPInternalServerErrCode, ModuleLDAPInternalServerErrMsg)
	// 16030001(invalid credential)
	ModuleLDAPInvalidCredentialErr = tkErr.Error(ModuleLDAPInvalidCredentialErrCode, ModuleLDAPInvalidCredentialErrMsg)
	// 16030002(user id not found)
	ModuleLDAPUserIDNotFoundErr = tkErr.Error(ModuleLDAPUserIDNotFoundErrCode, ModuleLDAPUserIDNotFoundErrMsg)
	// 16030003(user has been frozen)
	ModuleLDAPUserHasBeenFrozenErr = tkErr.Error(ModuleLDAPUserHasBeenFrozenErrCode, ModuleLDAPUserHasBeenFrozenErrMsg)
	// 16030004(user not found)
	ModuleLDAPUserNotFoundErr = tkErr.Error(ModuleLDAPUserNotFoundErrCode, ModuleLDAPUserNotFoundErrMsg)
)
