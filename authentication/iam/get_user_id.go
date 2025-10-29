package iam

import (
	"context"
	authCom "filestorage/authentication/common"
	cnt "filestorage/constants"

	cCnt "github.com/Zillaforge/pegasusiamclient/constants"
	"github.com/Zillaforge/pegasusiamclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtil "github.com/Zillaforge/toolkits/utilities"
	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
)

/*
GetUserID returns User ID by User Account

errors:
- 17000000(internal server error)
- 17000004(user not found)
*/
func (p *Provider) GetUserID(ctx context.Context, input *authCom.GetUserIDInput) (output *authCom.GetUserIDOutput, err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtil.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})
	userAccountInput := &pb.UserAccount{
		Account: input.Account,
	}
	userAccountOutput, userAccountErr := p.poolHandler.GetUserByAccount(userAccountInput, ctx)
	if userAccountErr != nil {
		if e, ok := tkErr.IsError(userAccountErr); ok {
			switch e.Code() {
			case cCnt.GPRCUserDoesNotExistErrCode:
				// 將 input.Value 由 string 轉成 *anypb.Any 類別
				anyData, newErr := anypb.New(&pb.GString{Val: &input.Account})
				if newErr != nil {
					zap.L().With(
						zap.String(cnt.Authentication, "anypb.New(...)"),
						zap.String("value", input.Account),
					).Error(newErr.Error())
					return nil, tkErr.New(cnt.AuthInternalServerErr)
				}

				// 呼叫 ListUsersByExtraValue gRPC function 根據條件取得所有的使用者
				listUsersByExtraValueInput := &pb.UpdateUserExtraInput{
					Key: mviper.GetString("filestorage.sftp.account_by_extra"),
					Val: anyData,
				}
				listUsersByExtraValueOutput, listUsersByExtraValueErr := p.poolHandler.ListUsersByExtraValue(listUsersByExtraValueInput, ctx)
				if listUsersByExtraValueErr != nil {
					zap.L().With(
						zap.String(cnt.Authentication, "p.poolHandler.ListUsersByExtraValue(...)"),
						zap.Any("input", listUsersByExtraValueInput),
					).Error(listUsersByExtraValueErr.Error())
					return nil, tkErr.New(cnt.AuthInternalServerErr)
				}

				// 若沒有任何使用者滿足條件，則回傳錯誤訊息
				if len(listUsersByExtraValueOutput.Data) == 0 {
					return nil, tkErr.New(cnt.AuthUserNotFoundErr)
				}

				// 不論多少位使用者滿足條件，以第一位為準
				user := listUsersByExtraValueOutput.Data[0]

				// 使用者帳號若被凍結，則回傳錯誤訊息
				if user.Frozen {
					return nil, tkErr.New(cnt.AuthUserIsFrozenErr, user)
				}

				// 更新使用者最後登入時間
				newInput := &pb.GString{
					Val: proto.String("0"),
				}
				lastLoginAt, newErr := anypb.New(newInput)
				if newErr != nil {
					zap.L().With(
						zap.String(cnt.Authentication, "anypb.New(...)"),
						zap.Any("src", newInput),
					).Error(newErr.Error())
					return nil, tkErr.New(cnt.AuthInternalServerErr).WithInner(err)
				}
				updateUserWithRespInput := &pb.UpdateInput{
					ID: user.ID,
					Data: map[string]*anypb.Any{
						_lastLoginAt: lastLoginAt,
					},
				}
				if _, updateUserWithRespErr := p.poolHandler.UpdateUserWithResp(updateUserWithRespInput, ctx); updateUserWithRespErr != nil {
					zap.L().With(
						zap.String(cnt.Authentication, "p.poolHandler.UpdateUserWithResp(...)"),
						zap.Any("input", updateUserWithRespInput),
					).Error(updateUserWithRespErr.Error())
					return nil, tkErr.New(cnt.AuthInternalServerErr)
				}
				return &authCom.GetUserIDOutput{
					ID: user.ID,
				}, nil
			}
		}
		zap.L().With(
			zap.String(cnt.Authentication, "p.poolHandler.GetUserByAccount(...)"),
			zap.String(cnt.RequestID, ctx.Value(cnt.RequestID).(string)),
			zap.Any("input", userAccountInput),
		).Error(userAccountErr.Error())
		return nil, tkErr.New(cnt.AuthInternalServerErr)
	}
	output = &authCom.GetUserIDOutput{
		ID: userAccountOutput.ID,
	}
	return output, nil
}
