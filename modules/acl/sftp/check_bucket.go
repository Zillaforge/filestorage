package sftp

import (
	"context"
	"filestorage/modules/acl/core"

	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h *Handler) CheckBucket(ctx context.Context) (err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"handler": &h,
		"err":     &err,
	})

	checkBucketInput := &core.CheckBucketInput{
		BucketName:     h.BucketName,
		ProjectID:      h.ProjectID,
		UserID:         h.UserID,
		PermissionType: h.getPermissionType(),
	}

	err = core.CheckBucket(ctx, checkBucketInput)
	if err != nil {
		return
	}

	return
}
