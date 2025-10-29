package iam

import (
	"context"
	authCom "filestorage/authentication/common"
	cnt "filestorage/constants"

	"go.uber.org/zap"
	"github.com/Zillaforge/pegasusiamclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtil "github.com/Zillaforge/toolkits/utilities"
)

/*
GetPublicKeyByUser returns RSA Public Key by User ID

errors:
- 17000000(internal server error)
*/
func (p *Provider) GetPublicKeyByUser(ctx context.Context, input *authCom.GetPublicKeyByUserInput) (output *authCom.GetPublicKeyByUserOutput, err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtil.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})
	listLDAPAttributeByUserInput := &pb.ListByUserInput{
		UserID: input.ID,
	}
	listLDAPAttributeByUserOutput, listLDAPAttributeByUserErr := p.poolHandler.ListLDAPAttributeByUser(listLDAPAttributeByUserInput, ctx)
	if listLDAPAttributeByUserErr != nil {
		if e, ok := tkErr.IsError(listLDAPAttributeByUserErr); ok {
			switch e.Code() {
			}
		}
		zap.L().With(
			zap.String(cnt.Authentication, "p.poolHandler.ListLDAPAttributeByUserInput(...)"),
			zap.String(cnt.RequestID, ctx.Value(cnt.RequestID).(string)),
			zap.Any("input", listLDAPAttributeByUserInput),
		).Error(err.Error())
		return nil, tkErr.New(cnt.AuthInternalServerErr)
	}
	output = &authCom.GetPublicKeyByUserOutput{}
	if len(listLDAPAttributeByUserOutput.Data) != 0 {
		output.PublicKey = listLDAPAttributeByUserOutput.Data[0].UserPublicKey
	}
	return output, nil
}
