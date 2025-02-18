package iservice

import (
	"context"
	"encoding/json"
	cnt "filestorage/constants"
	"fmt"
	"net/http"
	"time"

	"github.com/imroc/req/v3"
	"go.uber.org/zap"
)

type LoginInput struct {
	Application           string `json:"application"`
	ApplicationCredential string `json:"applicationCredential"`
	Name                  string `json:"name"`
	Credential            string `json:"credential"`
	TimeStamp             int64  `json:"timeStamp"`
	_                     struct{}
}

type LoginOutput struct {
	ErrorCode int    `json:"errorCode"`
	ErrorMsg  string `json:"errorMsg"`
}

func (h *Handler) Validate() bool {
	loginInput := &LoginInput{
		Application:           h.Application,
		ApplicationCredential: h.ApplicationCredential,
		Name:                  h.Account,
		Credential:            h.PassCode,
		TimeStamp:             time.Now().Unix(),
	}
	loginOutput := &LoginOutput{}
	byteLoginInput, marshalErr := json.Marshal(loginInput)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "json.Marshal(...)"),
			zap.Any("input", loginInput),
		).Error(marshalErr.Error())
		return false
	}

	client := req.C().SetBaseURL(fmt.Sprintf("%s/login/otp", h.Host)).SetTimeout(10 * time.Second).EnableInsecureSkipVerify()
	resp := client.Post().
		SetContentType("application/json").
		SetBodyBytes(byteLoginInput).
		SetRetryCount(5).
		SetRetryFixedInterval(5 * time.Second).
		Do(context.Background())
	if doErr := resp.Into(loginOutput); doErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "client.Post().SetContentType(...).SetBodyBytes(...).SetRetryCount(...).SetRetryFixedInterval(...).Do().Into(...)"),
		).Error(doErr.Error())
		return false
	}
	if resp.StatusCode != http.StatusOK {
		zap.L().With(
			zap.String(cnt.Module, "client.Post().SetContentType(...).SetBodyBytes(...).SetRetryCount(...).SetRetryFixedInterval(...).Do().Info(...)"),
		).Error(resp.String())
		return false
	}
	if loginOutput.ErrorCode == 0 && loginOutput.ErrorMsg == "Operator success." {
		return true
	}
	return false
}
