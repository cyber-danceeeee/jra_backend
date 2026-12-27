package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraBetOrders business-level http error codes.
// the jraBetOrdersNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraBetOrdersNO = 95
	jraBetOrdersName     = "jraBetOrders"
	jraBetOrdersBaseCode = errcode.HCode(jraBetOrdersNO)

	ErrCreateJraBetOrders     = errcode.NewError(jraBetOrdersBaseCode+1, "failed to create "+jraBetOrdersName)
	ErrDeleteByIDJraBetOrders = errcode.NewError(jraBetOrdersBaseCode+2, "failed to delete "+jraBetOrdersName)
	ErrUpdateByIDJraBetOrders = errcode.NewError(jraBetOrdersBaseCode+3, "failed to update "+jraBetOrdersName)
	ErrGetByIDJraBetOrders    = errcode.NewError(jraBetOrdersBaseCode+4, "failed to get "+jraBetOrdersName+" details")
	ErrListJraBetOrders       = errcode.NewError(jraBetOrdersBaseCode+5, "failed to list of "+jraBetOrdersName)

	// error codes are globally unique, adding 1 to the previous error code
)
