package sftp

import (
	"context"
	cnt "filestorage/constants"
	"filestorage/modules/acl/core"

	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h *Handler) CheckBucketCreator(ctx context.Context) (err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"handler": &h,
		"err":     &err,
	})

	checkBucketCreatorInput := &core.CheckBucketCreatorInput{
		BucketName: h.BucketName,
		ProjectID:  h.ProjectID,
		UserID:     h.UserID,
	}
	if err := core.CheckBucketCreator(ctx, checkBucketCreatorInput); err != nil {
		return err
	}

	allowMethodMap := getAllowMethodMap(mviper.GetStringSlice("filestorage.role_acls.bucket_creator"))
	if isValid, ok := allowMethodMap[h.Method]; !ok || !isValid {
		return tkErr.New(cnt.ACLAccessDeniedErr)
	}

	return
}
