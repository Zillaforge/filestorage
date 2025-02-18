package core

import (
	"context"
	cnt "filestorage/constants"

	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type CheckProjectInput struct {
	Role           string
	PermissionType BucketACLPermissionType
}

func CheckProject(ctx context.Context, input *CheckProjectInput) (err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})

	switch input.Role {
	case cnt.Blocked.String():
		// if project blocked, allow read only permission
		if input.PermissionType != Read {
			return tkErr.New(cnt.ACLProjectBlockedErr)
		}
	case cnt.Frozen.String():
		// if project frozen, allow read only permission
		if input.PermissionType != Read {
			return tkErr.New(cnt.ACLProjectFrozenErr)
		}
	case "":
		// empty role means the user isn't member of project
		return tkErr.New(cnt.ACLAccessDeniedErr)
	}

	return
}
