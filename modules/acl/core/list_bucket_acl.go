package core

import (
	"context"
	cnt "filestorage/constants"
	"fmt"

	"go.uber.org/zap"
	cs "github.com/Zillaforge/cloudstorageclient/v2/cloudstorage"
	"github.com/Zillaforge/cloudstorageclient/v2/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtil "github.com/Zillaforge/toolkits/utilities"
)

type ListBucketACLsInput struct {
	BucketName string
	ProjectID  string
	_          struct{}
}

type ListBucketACLsOutput struct {
	BucketACLs []*pb.BucketACLInfo
	_          struct{}
}

/*
ListBucketACLs 負責回傳 Bucket 的所有 ACLs，若資料庫的 Bucket ACLs 為空，
但 filestorage.use_default_bucket_acls = True，則使用 filestorage.default_bucket_acls 值作為其預設的 Bucket ACLs

錯誤：
- 16100000(internal server error)
*/
func ListBucketACLs(ctx context.Context, input *ListBucketACLsInput) (output *ListBucketACLsOutput, err error) {
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtil.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})

	if !DefaultBucketACLsIsInit {
		InitDefaultBucketACLs()
	}

	listBucketACLsInput := &pb.ListBucketACLsInput{
		Where: []string{
			fmt.Sprintf("name=%s", input.BucketName),
			fmt.Sprintf("projectId=%s", input.ProjectID),
		},
	}
	listBucketACLsOutput, err := cs.ListBucketACLs(listBucketACLsInput, ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "cs.ListBucketACLs(...)"),
			zap.String(cnt.RequestID, ctx.Value(cnt.RequestID).(string)),
			zap.Any("input", listBucketACLsInput),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ACLInternalServerErr)
	}
	output = &ListBucketACLsOutput{}
	if len(listBucketACLsOutput.Data) == 0 {
		if mviper.GetBool("filestorage.use_default_bucket_acls") {
			output.BucketACLs = append(output.BucketACLs, _defaultBucketACLs...)
		} else {
			return output, nil
		}
	} else {
		output.BucketACLs = listBucketACLsOutput.Data
	}
	return output, nil
}
