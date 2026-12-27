package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraMeetings business-level http error codes.
// the jraMeetingsNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraMeetingsNO = 87
	jraMeetingsName     = "jraMeetings"
	jraMeetingsBaseCode = errcode.HCode(jraMeetingsNO)

	ErrCreateJraMeetings     = errcode.NewError(jraMeetingsBaseCode+1, "failed to create "+jraMeetingsName)
	ErrDeleteByIDJraMeetings = errcode.NewError(jraMeetingsBaseCode+2, "failed to delete "+jraMeetingsName)
	ErrUpdateByIDJraMeetings = errcode.NewError(jraMeetingsBaseCode+3, "failed to update "+jraMeetingsName)
	ErrGetByIDJraMeetings    = errcode.NewError(jraMeetingsBaseCode+4, "failed to get "+jraMeetingsName+" details")
	ErrListJraMeetings       = errcode.NewError(jraMeetingsBaseCode+5, "failed to list of "+jraMeetingsName)

	// error codes are globally unique, adding 1 to the previous error code
)
