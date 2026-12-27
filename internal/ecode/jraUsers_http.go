package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraUsers business-level http error codes.
// the jraUsersNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraUsersNO = 55
	jraUsersName     = "jraUsers"
	jraUsersBaseCode = errcode.HCode(jraUsersNO)

	ErrCreateJraUsers     = errcode.NewError(jraUsersBaseCode+1, "failed to create "+jraUsersName)
	ErrDeleteByIDJraUsers = errcode.NewError(jraUsersBaseCode+2, "failed to delete "+jraUsersName)
	ErrUpdateByIDJraUsers = errcode.NewError(jraUsersBaseCode+3, "failed to update "+jraUsersName)
	ErrGetByIDJraUsers    = errcode.NewError(jraUsersBaseCode+4, "failed to get "+jraUsersName+" details")
	ErrListJraUsers       = errcode.NewError(jraUsersBaseCode+5, "failed to list of "+jraUsersName)

	// error codes are globally unique, adding 1 to the previous error code
)
