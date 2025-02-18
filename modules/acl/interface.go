package acl

import "context"

type ACLInf interface {
	CheckBucket(ctx context.Context) (err error)
	CheckBucketCreator(ctx context.Context) (err error)
	CheckRole(ctx context.Context) (err error)
	CheckProject(ctx context.Context) (err error)
}
