package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraRaces business-level http error codes.
// the jraRacesNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraRacesNO = 22
	jraRacesName     = "jraRaces"
	jraRacesBaseCode = errcode.HCode(jraRacesNO)

	ErrCreateJraRaces     = errcode.NewError(jraRacesBaseCode+1, "failed to create "+jraRacesName)
	ErrDeleteByIDJraRaces = errcode.NewError(jraRacesBaseCode+2, "failed to delete "+jraRacesName)
	ErrUpdateByIDJraRaces = errcode.NewError(jraRacesBaseCode+3, "failed to update "+jraRacesName)
	ErrGetByIDJraRaces    = errcode.NewError(jraRacesBaseCode+4, "failed to get "+jraRacesName+" details")
	ErrListJraRaces       = errcode.NewError(jraRacesBaseCode+5, "failed to list of "+jraRacesName)

	// error codes are globally unique, adding 1 to the previous error code
)
