package constants

type Method string

const (
	FTPDeleteDir  Method = "DeleteDir"
	FTPDeleteFile Method = "DeleteFile"
	FTPGetFile    Method = "GetFile"
	FTPListDir    Method = "ListDir"
	FTPMakeDir    Method = "MakeDir"
	FTPPutFile    Method = "PutFile"
	FTPRename     Method = "Rename"
	FTPStat       Method = "Stat"

	SFTPFileRead  Method = "FileRead"
	SFTPFileWrite Method = "FileWrite"
	SFTPList      Method = "List"
	SFTPMkdir     Method = "Mkdir"
	SFTPRemove    Method = "Remove"
	SFTPRename    Method = "Rename"
	SFTPRMDir     Method = "RMDir"
	SFTPSetStat   Method = "SetStat"
	SFTPStat      Method = "Stat"
	SFTPSymLink   Method = "SymLink"
)

func (m Method) String() string {
	return string(m)
}

type Role string

const (
	TenantAdmin  Role = "TENANT_ADMIN"
	TenantOwner  Role = "TENANT_OWNER"
	TenantMember Role = "TENANT_MEMBER"
	Blocked      Role = "BLOCKED"
	Frozen       Role = "FROZEN"
)

func (r Role) String() string {
	return string(r)
}
