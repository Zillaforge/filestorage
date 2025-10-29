package sftp

import (
	"context"
	"filestorage/modules/acl/core"

	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h *Handler) CheckRole(ctx context.Context) (err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"handler": &h,
		"err":     &err,
	})

	checkRoleInput := &core.CheckRoleInput{
		Role:           h.Role,
		PermissionType: h.getPermissionType(),
	}

	err = core.CheckRole(ctx, checkRoleInput)
	if err != nil {
		return
	}

	return
}
