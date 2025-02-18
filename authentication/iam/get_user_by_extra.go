package iam

import (
	"context"
	authCom "filestorage/authentication/common"
	cnt "filestorage/constants"

	"go.uber.org/zap"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"pegasus-cloud.com/aes/pegasusiamclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
)

/*
GetUserByExtra 回傳同時滿足 Key 與 Value 的使用者，
透過 ListUsersByExtraValue gRPC function 以 Key,Value 作為篩選條件，
取得所有滿足條件的使用者，若超過一個使用者匹配則回傳錯誤訊息，
檢查該使用者是否被凍結，
並更新該使用者最後登入時間後回傳使用者 UserID, Account 與 Namespace

errors:
- 17000000(internal server error)
- 17000002(the user has been frozen. please contact administrator)
- 17000005(user not found)
*/
func (p *Provider) GetUserByExtra(ctx context.Context, input *authCom.GetUserByExtraInput) (output *authCom.GetUserByExtraOutput, err error) {
	// 將 input.Value 由 string 轉成 *anypb.Any 類別
	anyData, newErr := anypb.New(&pb.GString{Val: &input.Value})
	if newErr != nil {
		zap.L().With(
			zap.String(cnt.Authentication, "anypb.New(...)"),
			zap.String("value", input.Value),
		).Error(newErr.Error())
		return nil, tkErr.New(cnt.AuthInternalServerErr)
	}

	// 呼叫 ListUsersByExtraValue gRPC function 根據條件取得所有的使用者
	listUsersByExtraValueInput := &pb.UpdateUserExtraInput{
		Key: input.Key,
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
		return nil, tkErr.New(cnt.AuthInternalServerErr)
	}

	// 不論多少位使用者滿足條件，以第一位為準
	user := listUsersByExtraValueOutput.Data[0]

	// 使用者帳號若被凍結，則回傳錯誤訊息
	if user.Frozen {
		return nil, tkErr.New(cnt.AuthUserHasBeenFrozenErr)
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

	return &authCom.GetUserByExtraOutput{
		UserID:    user.ID,
		Account:   user.Account,
		Namespace: user.Namespace,
	}, nil
}
