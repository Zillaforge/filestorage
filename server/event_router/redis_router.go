package eventrouter

import (
	"context"
	"encoding/json"
	cnt "filestorage/constants"
	eventConsumeCom "filestorage/modules/eventconsume/common"
	util "filestorage/utility"

	iamCtl "filestorage/controllers/iamconsumer"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func IAMConsumerRouter(ctx context.Context, message interface{}) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = util.MustGetContextRequestID(ctx)
		input     = &eventConsumeCom.Data{}
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)

	var err error
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})

	if err = json.Unmarshal([]byte(message.(string)), input); err != nil {
		zap.L().With(
			zap.String(cnt.Server, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("payloadData", input),
		).Error(err.Error())
		return
	}

	switch input.Action {
	case iamCtl.EventCreateProject:
		iamCtl.CreateProject(ctx, iamCtl.UnmarshalCreateProject(input))
	}
}
