package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraBetOrderLines business-level http error codes.
// the jraBetOrderLinesNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraBetOrderLinesNO = 71
	jraBetOrderLinesName     = "jraBetOrderLines"
	jraBetOrderLinesBaseCode = errcode.HCode(jraBetOrderLinesNO)

	ErrCreateJraBetOrderLines     = errcode.NewError(jraBetOrderLinesBaseCode+1, "failed to create "+jraBetOrderLinesName)
	ErrDeleteByIDJraBetOrderLines = errcode.NewError(jraBetOrderLinesBaseCode+2, "failed to delete "+jraBetOrderLinesName)
	ErrUpdateByIDJraBetOrderLines = errcode.NewError(jraBetOrderLinesBaseCode+3, "failed to update "+jraBetOrderLinesName)
	ErrGetByIDJraBetOrderLines    = errcode.NewError(jraBetOrderLinesBaseCode+4, "failed to get "+jraBetOrderLinesName+" details")
	ErrListJraBetOrderLines       = errcode.NewError(jraBetOrderLinesBaseCode+5, "failed to list of "+jraBetOrderLinesName)

	// error codes are globally unique, adding 1 to the previous error code
)
