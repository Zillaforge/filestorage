package iam

import "filestorage/modules/totp/core"

func (h *Handler) Validate() bool {
	return core.Validate(h.PassCode, h.Secret)
}
