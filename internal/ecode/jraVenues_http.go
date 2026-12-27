package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraVenues business-level http error codes.
// the jraVenuesNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraVenuesNO = 75
	jraVenuesName     = "jraVenues"
	jraVenuesBaseCode = errcode.HCode(jraVenuesNO)

	ErrCreateJraVenues     = errcode.NewError(jraVenuesBaseCode+1, "failed to create "+jraVenuesName)
	ErrDeleteByIDJraVenues = errcode.NewError(jraVenuesBaseCode+2, "failed to delete "+jraVenuesName)
	ErrUpdateByIDJraVenues = errcode.NewError(jraVenuesBaseCode+3, "failed to update "+jraVenuesName)
	ErrGetByIDJraVenues    = errcode.NewError(jraVenuesBaseCode+4, "failed to get "+jraVenuesName+" details")
	ErrListJraVenues       = errcode.NewError(jraVenuesBaseCode+5, "failed to list of "+jraVenuesName)

	// error codes are globally unique, adding 1 to the previous error code
)
