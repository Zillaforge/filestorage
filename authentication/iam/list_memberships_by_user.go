package iam

import (
	"context"
	authCom "filestorage/authentication/common"
	cnt "filestorage/constants"
	"filestorage/utility"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/pegasusiamclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtil "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
ListMembershipsByUser returns all of memberships by User ID

errors:
- 17000000(internal server error)
*/
func (p *Provider) ListMembershipsByUser(ctx context.Context, input *authCom.ListMembershipsInput) (output *authCom.ListMembershipsOutput, err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtil.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})

	if input.UserID == "" {
		// userID == "" will list all memberships, avoid this case
		err = tkErr.New(cnt.AuthInvalidUserErr, input.UserID)
		zap.L().With(
			zap.String(cnt.Authentication, "input.UserID == \"\""),
			zap.String(cnt.RequestID, ctx.Value(cnt.RequestID).(string)),
			zap.Any("input", input),
		).Error(err.Error())
		return
	}

	listMembershipsByUserInput := &pb.ListMembershipByUserInput{
		UserID: input.UserID,
		Data: &pb.LimitOffset{
			Limit:  -1,
			Offset: 0,
		},
	}
	listMembershipsByUserOutput, listMembershipsByUserErr := p.poolHandler.ListMembershipsByUser(listMembershipsByUserInput, ctx)
	if listMembershipsByUserErr != nil {
		if e, ok := tkErr.IsError(listMembershipsByUserErr); ok {
			// TODO: to be defined later
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Authentication, "p.poolHandler.GetUserByAccount(...)"),
			zap.String(cnt.RequestID, ctx.Value(cnt.RequestID).(string)),
			zap.Any("input", listMembershipsByUserInput),
		).Error(err.Error())
		return nil, tkErr.New(cnt.AuthInternalServerErr)
	}
	output = &authCom.ListMembershipsOutput{}
	for _, membership := range listMembershipsByUserOutput.Data {
		output.Memberships = append(output.Memberships, authCom.MemberJoin{
			ProjectID:  membership.ProjectID,
			TenantRole: membership.TenantRole,
			Frozen:     membership.Frozen,
			Extra:      utility.Bytes2Extra(membership.Extra),
		})
	}
	return output, nil
}
