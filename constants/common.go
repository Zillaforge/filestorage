package constants

const (
	Name           = "FileStorage"
	PascalCaseName = "FileStorage"
	SnakeCaseName  = "file_storage"
	KebabCaseName  = "file-storage"
	UpperAbbrName  = "PT"
	LowerAbbrName  = "fs"

	Kind                 = PascalCaseName
	Version              = "0.1.2"
	APIPrefix            = "/" + LowerAbbrName + "/api/"
	APIVersion           = "v1"
	GlobalConfigPath     = "etc/ASUS"
	GlobalConfigFilename = KebabCaseName + ".yaml"
	ProductUUIDFilePath  = "/sys/class/dmi/id/product_uuid"

	//Workflow log
	RequestID      = "Request-ID"
	Middleware     = "Middleware"
	Authentication = "Authentication"
	Storage        = "Storage"
	Controller     = "Controller"
	Server         = "Server"
	Module         = "Module"
	Cmd            = "Cmd"
	Plugin         = "Plugin"

	// Query Keys ...
	QueryToken = "token"

	// Header Keys ...
	HdrHostID                = "Host-ID"
	HdrLocationID            = "Location-ID"
	HdrVersionID             = "Version-ID"
	HdrAuthorization         = "Authorization"
	HdrProjectIDFromKong     = "Project-ID"
	HdrUserIDFromKong        = "User-ID"
	HdrUserRoleFromKong      = "User-Role"
	HdrProjectActiveFromKong = "Project-Active"
	HdrSystemAdminFromKong   = "System-Admin"
	HdrUserAccountFromKong   = "User-Account"

	// Context
	CtxLocationID      = HdrLocationID
	CtxHostID          = HdrHostID
	CtxUserID          = "ctxUserID"
	CtxUserAccount     = "ctxUserAccount"
	CtxProjectID       = "ctxProjectID"
	CtxTenantRole      = "ctxTenantRole"
	CtxOperationName   = "ctxOperationName"
	CtxCreator         = "ctxCreator"
	CtxProjectIDMap    = "ctxProjectIDMap"
	CtxProjectNameMap  = "ctxProjectNameMap"
	CtxProjectRoleMap  = "ctxProjectRoleMap"
	CtxProjectExtraKey = "ctxProjectExtraKey"

	// Params
	ParamProjectID = "project-id"
	ParamModelID   = "model-id"
	ParamReleaseID = "release-id"
	ParamShareID   = "share-id"
	ParamSecretID  = "secret-id"

	//ReconcileKey ...
	ReconcileKey = "eventpublish"
	SyncKey      = "syncevent"
	AsyncKey     = "asyncevent"
)

type CtxWithExtraVal struct{}
