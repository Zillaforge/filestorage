package core

import (
	"context"
	cnt "filestorage/constants"

	"pegasus-cloud.com/aes/cloudstorageclient/v2/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type CheckBucketInput struct {
	BucketName     string
	ProjectID      string
	UserID         string
	PermissionType BucketACLPermissionType
}

func CheckBucket(ctx context.Context, input *CheckBucketInput) (err error) {
	var (
		isValid = false
	)

	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})
	listBucketACLsInput := &ListBucketACLsInput{
		BucketName: input.BucketName,
		ProjectID:  input.ProjectID,
	}
	listBucketACLsOutput, err := ListBucketACLs(ctx, listBucketACLsInput)
	if err != nil {
		if err, ok := tkErr.IsError(err); ok {
			return err
		}
		return tkErr.New(cnt.ACLInternalServerErr)
	}

	for _, bucketACL := range listBucketACLsOutput.BucketACLs {
		if isGranteeTypeValid(bucketACL, input.UserID) && isPermissionTypeValid(bucketACL, input.PermissionType.String()) {
			isValid = true
			break
		}
	}
	if !isValid {
		return tkErr.New(cnt.ACLAccessDeniedErr)
	}

	return
}

func isGranteeTypeValid(bucketACL *pb.BucketACLInfo, userID string) bool {
	return (bucketACL.GranteeType == URIGranteeType.String() && bucketACL.Grantee == AuthenticatedUsers.String()) ||
		(bucketACL.GranteeType == IDGranteeType.String() && bucketACL.Grantee == userID)
}

func isPermissionTypeValid(bucketACL *pb.BucketACLInfo, permissionType string) bool {
	return bucketACL.Permission == permissionType ||
		bucketACL.Permission == FullControl.String()
}
