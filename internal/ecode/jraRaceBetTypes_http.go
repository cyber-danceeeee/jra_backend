package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraRaceBetTypes business-level http error codes.
// the jraRaceBetTypesNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraRaceBetTypesNO = 26
	jraRaceBetTypesName     = "jraRaceBetTypes"
	jraRaceBetTypesBaseCode = errcode.HCode(jraRaceBetTypesNO)

	ErrCreateJraRaceBetTypes     = errcode.NewError(jraRaceBetTypesBaseCode+1, "failed to create "+jraRaceBetTypesName)
	ErrDeleteByIDJraRaceBetTypes = errcode.NewError(jraRaceBetTypesBaseCode+2, "failed to delete "+jraRaceBetTypesName)
	ErrUpdateByIDJraRaceBetTypes = errcode.NewError(jraRaceBetTypesBaseCode+3, "failed to update "+jraRaceBetTypesName)
	ErrGetByIDJraRaceBetTypes    = errcode.NewError(jraRaceBetTypesBaseCode+4, "failed to get "+jraRaceBetTypesName+" details")
	ErrListJraRaceBetTypes       = errcode.NewError(jraRaceBetTypesBaseCode+5, "failed to list of "+jraRaceBetTypesName)

	// error codes are globally unique, adding 1 to the previous error code
)
