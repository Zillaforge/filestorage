package constants

import (
	"fmt"
	"strconv"
)

/*
ServiceID: an int [ 0 - 99 ]
Service.ID 註冊後就無法更改，要是要更改請要通知 UI/UX Team或 Nokia Du(杜岳霖)
註冊 ServiceID請至 gitlab wiki 表格
(<gitlab-url>/aes/pegasus-guide/pegasuscontainerimagebuilder/-/wikis/develop-environment-(docker-compose)#serviceid-table)

actionIDRange: 代表 ActionID 的數量上限
如果 actionIDRange 是 1000, 代表 ActionID: [ 0 - 999 ] + serviceID * 1000
Ex: serviceID = 14, actionIDRange = 1000, ActionID: [ 14000 - 14999 ]
*/
const (
	serviceID     = 28
	actionIDRange = 1000
)

var (
	accessLoggerInfoNameMap map[string]*AccessLoggerInfo = make(map[string]*AccessLoggerInfo)
	accessLoggerInfoIDMap   map[int]*AccessLoggerInfo    = make(map[int]*AccessLoggerInfo)
)

type AccessLoggerInfo struct {
	// ID 固定正數值且不可以重複
	ID int
	// Name 須具備標準格式
	Name string
}

func new(id int, name string) AccessLoggerInfo {
	if id >= actionIDRange || id < 0 {
		id = id % actionIDRange
	}
	id = id + serviceID*actionIDRange
	alInfo := AccessLoggerInfo{id, name}

	if _, exist := accessLoggerInfoNameMap[alInfo.Name]; exist {
		panic(fmt.Sprintf("access logger name is duplicate: %s", alInfo.Name))
	}
	if _, exist := accessLoggerInfoIDMap[alInfo.ID]; exist {
		panic(fmt.Sprintf("access logger id is duplicate: %d", alInfo.ID))
	}
	accessLoggerInfoNameMap[alInfo.Name] = &alInfo
	accessLoggerInfoIDMap[alInfo.ID] = &alInfo
	return alInfo
}

func GetAccessLoggerInfo(name string) *AccessLoggerInfo {
	if v, ok := accessLoggerInfoNameMap[name]; ok {
		return v
	}
	return nil
}

func InsertNewAccessLoggerInfo(actionName string, actionID int) AccessLoggerInfo {
	return new(actionID, actionName)
}

func GetAccessLoggerServiceIDStr() string {
	return strconv.Itoa(serviceID)
}

// AccessLoggerInfo 是用來收集 RESTful API的事件名稱與數字編號的關係。
//
// AccessLoggerInfo.Name須有特定格式來作為不同資源區分。格式會採用如下
//
// <category name>:<operation or action name>
//
// 目前已知的 <category name> 有： user, admin, system分別表示 使用者RESTful
// 管理者RESTful以及系統類型
//
// 特別注意：
// 1). AccessLoggerInfo.ID 註冊後就無法更改，要是要更改請要通知 UI/UX Team或 Nokia Du(杜岳霖)
//

var (
	// Category name : system
	// CategoryName=system通常運作於系統本身或使用者/管理者的間接行為。
	// e.g. SysAsyncPublishProcess AccessLoggerInfo = new(999, "system:SysAsyncPublishProcess")

	// Category name: user
	// 運作於使用者 RESTful API的動作，都需要為 `user:`開頭的前綴
	// e.g. UserVersion AccessLoggerInfo = new(0, "user:Version")
	UserFTPDeleteDir   AccessLoggerInfo = new(200, "ftp:DeleteDir")
	UserFTPDeleteFile  AccessLoggerInfo = new(201, "ftp:DeleteFile")
	UserFTPGetFile     AccessLoggerInfo = new(202, "ftp:GetFile")
	UserFTPListDir     AccessLoggerInfo = new(203, "ftp:ListDir")
	UserFTPMakeDir     AccessLoggerInfo = new(204, "ftp:MakeDir")
	UserFTPPutFile     AccessLoggerInfo = new(205, "ftp:PutFile")
	UserFTPRename      AccessLoggerInfo = new(206, "ftp:Rename")
	UserFTPStat        AccessLoggerInfo = new(207, "ftp:Stat")
	UserFTPLogin       AccessLoggerInfo = new(208, "ftp:Login")
	UserFTPLoginFailed AccessLoggerInfo = new(209, "ftp:LoginFailed")

	UserSFTPReadFile    AccessLoggerInfo = new(210, "sftp:ReadFile")
	UserSFTPWriteFile   AccessLoggerInfo = new(211, "sftp:WriteFile")
	UserSFTPList        AccessLoggerInfo = new(212, "sftp:List")
	UserSFTPMkDir       AccessLoggerInfo = new(213, "sftp:MkDir")
	UserSFTPRemove      AccessLoggerInfo = new(214, "sftp:Remove")
	UserSFTPRename      AccessLoggerInfo = new(215, "sftp:Rename")
	UserSFTPRmDir       AccessLoggerInfo = new(216, "sftp:RmDir")
	UserSFTPSetStat     AccessLoggerInfo = new(217, "sftp:SetStat")
	UserSFTPStat        AccessLoggerInfo = new(218, "sftp:Stat")
	UserSFTPSymlink     AccessLoggerInfo = new(219, "sftp:Symlink")
	UserSFTPLogin       AccessLoggerInfo = new(220, "sftp:Login")
	UserSFTPLoginFailed AccessLoggerInfo = new(221, "sftp:LoginFailed")

	// Category name: admin
	// 運作於管理者 RESTful API的動作，都需要為 `admin:`開頭的前綴
	// Start ID from 300
	AdminSample AccessLoggerInfo = new(300, "admin:Sample")
)
