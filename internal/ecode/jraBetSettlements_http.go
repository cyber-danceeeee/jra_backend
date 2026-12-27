package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraBetSettlements business-level http error codes.
// the jraBetSettlementsNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraBetSettlementsNO = 68
	jraBetSettlementsName     = "jraBetSettlements"
	jraBetSettlementsBaseCode = errcode.HCode(jraBetSettlementsNO)

	ErrCreateJraBetSettlements     = errcode.NewError(jraBetSettlementsBaseCode+1, "failed to create "+jraBetSettlementsName)
	ErrDeleteByIDJraBetSettlements = errcode.NewError(jraBetSettlementsBaseCode+2, "failed to delete "+jraBetSettlementsName)
	ErrUpdateByIDJraBetSettlements = errcode.NewError(jraBetSettlementsBaseCode+3, "failed to update "+jraBetSettlementsName)
	ErrGetByIDJraBetSettlements    = errcode.NewError(jraBetSettlementsBaseCode+4, "failed to get "+jraBetSettlementsName+" details")
	ErrListJraBetSettlements       = errcode.NewError(jraBetSettlementsBaseCode+5, "failed to list of "+jraBetSettlementsName)

	// error codes are globally unique, adding 1 to the previous error code
)
