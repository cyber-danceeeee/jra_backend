package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraInformationLinks business-level http error codes.
// the jraInformationLinksNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraInformationLinksNO = 72
	jraInformationLinksName     = "jraInformationLinks"
	jraInformationLinksBaseCode = errcode.HCode(jraInformationLinksNO)

	ErrCreateJraInformationLinks     = errcode.NewError(jraInformationLinksBaseCode+1, "failed to create "+jraInformationLinksName)
	ErrDeleteByIDJraInformationLinks = errcode.NewError(jraInformationLinksBaseCode+2, "failed to delete "+jraInformationLinksName)
	ErrUpdateByIDJraInformationLinks = errcode.NewError(jraInformationLinksBaseCode+3, "failed to update "+jraInformationLinksName)
	ErrGetByIDJraInformationLinks    = errcode.NewError(jraInformationLinksBaseCode+4, "failed to get "+jraInformationLinksName+" details")
	ErrListJraInformationLinks       = errcode.NewError(jraInformationLinksBaseCode+5, "failed to list of "+jraInformationLinksName)

	// error codes are globally unique, adding 1 to the previous error code
)
