package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraWin5Legs business-level http error codes.
// the jraWin5LegsNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraWin5LegsNO = 7
	jraWin5LegsName     = "jraWin5Legs"
	jraWin5LegsBaseCode = errcode.HCode(jraWin5LegsNO)

	ErrCreateJraWin5Legs     = errcode.NewError(jraWin5LegsBaseCode+1, "failed to create "+jraWin5LegsName)
	ErrDeleteByIDJraWin5Legs = errcode.NewError(jraWin5LegsBaseCode+2, "failed to delete "+jraWin5LegsName)
	ErrUpdateByIDJraWin5Legs = errcode.NewError(jraWin5LegsBaseCode+3, "failed to update "+jraWin5LegsName)
	ErrGetByIDJraWin5Legs    = errcode.NewError(jraWin5LegsBaseCode+4, "failed to get "+jraWin5LegsName+" details")
	ErrListJraWin5Legs       = errcode.NewError(jraWin5LegsBaseCode+5, "failed to list of "+jraWin5LegsName)

	// error codes are globally unique, adding 1 to the previous error code
)
