package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraRaceDays business-level http error codes.
// the jraRaceDaysNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraRaceDaysNO = 58
	jraRaceDaysName     = "jraRaceDays"
	jraRaceDaysBaseCode = errcode.HCode(jraRaceDaysNO)

	ErrCreateJraRaceDays     = errcode.NewError(jraRaceDaysBaseCode+1, "failed to create "+jraRaceDaysName)
	ErrDeleteByIDJraRaceDays = errcode.NewError(jraRaceDaysBaseCode+2, "failed to delete "+jraRaceDaysName)
	ErrUpdateByIDJraRaceDays = errcode.NewError(jraRaceDaysBaseCode+3, "failed to update "+jraRaceDaysName)
	ErrGetByIDJraRaceDays    = errcode.NewError(jraRaceDaysBaseCode+4, "failed to get "+jraRaceDaysName+" details")
	ErrListJraRaceDays       = errcode.NewError(jraRaceDaysBaseCode+5, "failed to list of "+jraRaceDaysName)

	// error codes are globally unique, adding 1 to the previous error code
)
