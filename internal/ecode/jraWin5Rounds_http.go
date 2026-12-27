package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraWin5Rounds business-level http error codes.
// the jraWin5RoundsNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraWin5RoundsNO = 78
	jraWin5RoundsName     = "jraWin5Rounds"
	jraWin5RoundsBaseCode = errcode.HCode(jraWin5RoundsNO)

	ErrCreateJraWin5Rounds     = errcode.NewError(jraWin5RoundsBaseCode+1, "failed to create "+jraWin5RoundsName)
	ErrDeleteByIDJraWin5Rounds = errcode.NewError(jraWin5RoundsBaseCode+2, "failed to delete "+jraWin5RoundsName)
	ErrUpdateByIDJraWin5Rounds = errcode.NewError(jraWin5RoundsBaseCode+3, "failed to update "+jraWin5RoundsName)
	ErrGetByIDJraWin5Rounds    = errcode.NewError(jraWin5RoundsBaseCode+4, "failed to get "+jraWin5RoundsName+" details")
	ErrListJraWin5Rounds       = errcode.NewError(jraWin5RoundsBaseCode+5, "failed to list of "+jraWin5RoundsName)

	// error codes are globally unique, adding 1 to the previous error code
)
