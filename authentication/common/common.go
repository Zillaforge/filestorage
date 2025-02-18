package common

import (
	"context"
)

type Provider interface {
	/*
		GetUserID returns User ID by Account

		errors:
		- 17000000(internal server error)
		- 17000004(user not found)
	*/
	GetUserID(ctx context.Context, input *GetUserIDInput) (output *GetUserIDOutput, err error)

	/*
		ListMembershipsByUser returns all of Memberships by User ID

		errors:
		- 17000000(internal server error)
	*/
	ListMembershipsByUser(ctx context.Context, input *ListMembershipsInput) (output *ListMembershipsOutput, err error)

	/*
		GetUserID returns RSA Public Key by User ID

		errors:
		- 17000000(internal server error)
	*/
	GetPublicKeyByUser(ctx context.Context, input *GetPublicKeyByUserInput) (output *GetPublicKeyByUserOutput, err error)

	/*
		GetUser returns User info by User ID

		errors:
		- 17000000(internal server error)
		- 17000004(user not found)
	*/
	GetUser(ctx context.Context, input *GetUserInput) (output *GetUserOutput, err error)

	/*
		GetUserByExtra 回傳同時滿足 Key 與 Value 的使用者，
		透過 ListUsersByExtraValue gRPC function 以 Key,Value 作為篩選條件，
		取得所有滿足條件的使用者，以第一個使用者為準，檢查該使用者是否被凍結，
		並更新該使用者最後登入時間後回傳使用者 UserID 與 Namespace

		errors:
		- 17000000(internal server error)
		- 17000002(the user has been frozen. please contact administrator)
		- 17000005(user not found)
	*/
	GetUserByExtra(ctx context.Context, input *GetUserByExtraInput) (output *GetUserByExtraOutput, err error)
}
