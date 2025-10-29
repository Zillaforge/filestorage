package core

import (
	cnt "filestorage/constants"
	"strings"

	"github.com/Zillaforge/cloudstorageclient/v2/pb"
	"github.com/Zillaforge/toolkits/mviper"
)

type BaseHandler struct {
	Method     cnt.Method
	BucketName string
	ProjectID  string
	UserID     string
	Role       string
	_          struct{}
}

type BucketACLGranteeType string

func (t BucketACLGranteeType) String() string {
	return string(t)
}

const URIGranteeType BucketACLGranteeType = "URI"
const IDGranteeType BucketACLGranteeType = "ID"
const EmailAddressType BucketACLGranteeType = "EmailAddress"

type URIGranteeKind string

func (k URIGranteeKind) String() string {
	return string(k)
}

const AuthenticatedUsers URIGranteeKind = "http://acs.amazonaws.com/groups/global/AuthenticatedUsers"
const AllUsersGroup URIGranteeKind = "http://acs.amazonaws.com/groups/global/AllUsers"
const LogDeliveryGroup URIGranteeKind = "http://acs.amazonaws.com/groups/s3/LogDelivery"

type BucketACLPermissionType string

func (p BucketACLPermissionType) String() string {
	return string(p)
}

const FullControl BucketACLPermissionType = "FULL_CONTROL"
const Write BucketACLPermissionType = "WRITE"
const Read BucketACLPermissionType = "READ"

var _defaultBucketACLs []*pb.BucketACLInfo

// DefaultBucketACLsIsInit 變數紀錄當前是否已經將預設的 Bucket ACLs 轉換成陣列儲存在 _defaultBucketACLs 變數中
var DefaultBucketACLsIsInit = false

/*
初始化當前 Config 內定義的 Bucket ACL 並且儲存在 _defaultBucketACLs 全域變數內，如：

default_bucket_acls:
- authenticated_users:full_control

經過處理後變成：

	[]*pb.BucketACLInfo{
		DisplayName: "",
		Grantee: "http://acs.amazonaws.com/groups/global/AuthenticatedUsers",
		GranteeType: "URI",
		Permission: "FULL_CONTROL",
		ProjectID: "",
		ProjectID: "",
	}
*/
func InitDefaultBucketACLs() {
	for _, acl := range mviper.GetStringSlice("filestorage.default_bucket_acls") {
		// 解析格式
		// splitACL[0] 為 Grantee: authenticated_users, all_users
		// splitACL[1] 為 Permission: read, write, read_acp, write_acp, full_control
		splitACL := strings.Split(acl, ":")
		// 解析後長度不為 2 視為無效的 ACL 設定
		if len(splitACL) != 2 {
			continue
		}
		var grantee string
		switch splitACL[0] {
		case "authenticated_users":
			grantee = AuthenticatedUsers.String()
		case "all_users":
			grantee = AllUsersGroup.String()
		default:
			// 若 Grantee 為不合法的值，則進入迴圈下一筆
			continue
		}
		var permission string
		switch splitACL[1] {
		case "read":
			permission = Read.String()
		case "write":
			permission = Write.String()
		case "full_control":
			permission = FullControl.String()
		default:
			// 若 Permission 為不合法的值，則進入迴圈下一筆
			continue
		}
		_defaultBucketACLs = append(_defaultBucketACLs, &pb.BucketACLInfo{
			GranteeType: URIGranteeType.String(),
			Grantee:     grantee,
			Permission:  permission,
		})
	}
	// 若轉換完成，將結果儲存在 _defaultBucketACLs 變數中，並且將 _defaultBucketACLsIsInit 更改為 True
	DefaultBucketACLsIsInit = true
}
