package sftp

import (
	"context"
	"filestorage/modules/acl/core"

	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (h *Handler) CheckProject(ctx context.Context) (err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"handler": &h,
		"err":     &err,
	})

	checkProjectInput := &core.CheckProjectInput{
		Role:           h.Role,
		PermissionType: h.getPermissionType(),
	}

	err = core.CheckProject(ctx, checkProjectInput)
	if err != nil {
		return
	}

	return
}
