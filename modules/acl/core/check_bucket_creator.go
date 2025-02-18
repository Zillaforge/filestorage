package core

import (
	"context"
	cnt "filestorage/constants"

	"go.uber.org/zap"
	cs "pegasus-cloud.com/aes/cloudstorageclient/v2/cloudstorage"
	cCnt "pegasus-cloud.com/aes/cloudstorageclient/v2/constants"
	"pegasus-cloud.com/aes/cloudstorageclient/v2/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type CheckBucketCreatorInput struct {
	BucketName string
	ProjectID  string
	UserID     string
}

func CheckBucketCreator(ctx context.Context, input *CheckBucketCreatorInput) (err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})

	// 取得 Bucket Info
	getBucketInfoInput := &pb.GetBucketInfoInput{
		ProjectID:  input.ProjectID,
		BucketName: input.BucketName,
	}
	getBucketInfoOutput, err := cs.GetBucketInfo(getBucketInfoInput, ctx)
	if err != nil {
		if err, ok := tkErr.IsError(err); ok {
			switch err.Code() {
			case cCnt.GRPCBucketInfoNotFoundErrCode:
				// 若 Bucket Info 不存在，則回傳 16100001(bucket not found) 錯誤
				return tkErr.New(cnt.ACLBucketNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.Module, "cs.GetBucketInfo(...)"),
			zap.String(cnt.RequestID, ctx.Value(cnt.RequestID).(string)),
			zap.Any("input", getBucketInfoInput),
		).Error(err.Error())
		return tkErr.New(cnt.ACLInternalServerErr)
	}

	if input.UserID != getBucketInfoOutput.Creator {
		return tkErr.New(cnt.ACLAccessDeniedErr)
	}

	return
}
