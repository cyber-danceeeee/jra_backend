package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraRunners business-level http error codes.
// the jraRunnersNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraRunnersNO = 53
	jraRunnersName     = "jraRunners"
	jraRunnersBaseCode = errcode.HCode(jraRunnersNO)

	ErrCreateJraRunners     = errcode.NewError(jraRunnersBaseCode+1, "failed to create "+jraRunnersName)
	ErrDeleteByIDJraRunners = errcode.NewError(jraRunnersBaseCode+2, "failed to delete "+jraRunnersName)
	ErrUpdateByIDJraRunners = errcode.NewError(jraRunnersBaseCode+3, "failed to update "+jraRunnersName)
	ErrGetByIDJraRunners    = errcode.NewError(jraRunnersBaseCode+4, "failed to get "+jraRunnersName+" details")
	ErrListJraRunners       = errcode.NewError(jraRunnersBaseCode+5, "failed to list of "+jraRunnersName)

	// error codes are globally unique, adding 1 to the previous error code
)
