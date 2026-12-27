package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraOddsQuotes business-level http error codes.
// the jraOddsQuotesNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraOddsQuotesNO = 45
	jraOddsQuotesName     = "jraOddsQuotes"
	jraOddsQuotesBaseCode = errcode.HCode(jraOddsQuotesNO)

	ErrCreateJraOddsQuotes     = errcode.NewError(jraOddsQuotesBaseCode+1, "failed to create "+jraOddsQuotesName)
	ErrDeleteByIDJraOddsQuotes = errcode.NewError(jraOddsQuotesBaseCode+2, "failed to delete "+jraOddsQuotesName)
	ErrUpdateByIDJraOddsQuotes = errcode.NewError(jraOddsQuotesBaseCode+3, "failed to update "+jraOddsQuotesName)
	ErrGetByIDJraOddsQuotes    = errcode.NewError(jraOddsQuotesBaseCode+4, "failed to get "+jraOddsQuotesName+" details")
	ErrListJraOddsQuotes       = errcode.NewError(jraOddsQuotesBaseCode+5, "failed to list of "+jraOddsQuotesName)

	// error codes are globally unique, adding 1 to the previous error code
)
