package common

type ListMembershipsInput struct {
	UserID string
	_      struct{}
}

type ListMembershipsOutput struct {
	Memberships []MemberJoin
	_           struct{}
}

type MemberJoin struct {
	ProjectID  string
	TenantRole string
	Frozen     bool
	Extra      map[string]interface{}
}
