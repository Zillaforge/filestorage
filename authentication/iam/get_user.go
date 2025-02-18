package iam

import (
	"context"
	authCom "filestorage/authentication/common"
	cnt "filestorage/constants"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/pegasusiamclient/constants"
	"pegasus-cloud.com/aes/pegasusiamclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtil "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
GetUser returns User info by User ID

errors:
- 17000000(internal server error)
- 17000004(user not found)
*/
func (p *Provider) GetUser(ctx context.Context, input *authCom.GetUserInput) (output *authCom.GetUserOutput, err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtil.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})
	getUserInput := &pb.UserID{
		ID: input.ID,
	}
	getUserOutput, getUserErr := p.poolHandler.GetUser(getUserInput, ctx)
	if getUserErr != nil {
		if e, ok := tkErr.IsError(getUserErr); ok {
			switch e.Code() {
			case cCnt.GPRCUserDoesNotExistErrCode:
				return nil, tkErr.New(cnt.AuthUserNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.Authentication, "p.poolHandler.GetUserByAccount(...)"),
			zap.String(cnt.RequestID, ctx.Value(cnt.RequestID).(string)),
			zap.Any("input", getUserInput),
		).Error(err.Error())
		return nil, tkErr.New(cnt.AuthInternalServerErr)
	}
	output = &authCom.GetUserOutput{
		Namespace: getUserOutput.Namespace,
		MfaSecret: getUserOutput.MfaSecret,
	}
	return output, nil
}
