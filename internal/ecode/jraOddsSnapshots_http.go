package ecode

import (
	"github.com/go-dev-frame/sponge/pkg/errcode"
)

// jraOddsSnapshots business-level http error codes.
// the jraOddsSnapshotsNO value range is 1~999, if the same error code is used, it will cause panic.
var (
	jraOddsSnapshotsNO = 66
	jraOddsSnapshotsName     = "jraOddsSnapshots"
	jraOddsSnapshotsBaseCode = errcode.HCode(jraOddsSnapshotsNO)

	ErrCreateJraOddsSnapshots     = errcode.NewError(jraOddsSnapshotsBaseCode+1, "failed to create "+jraOddsSnapshotsName)
	ErrDeleteByIDJraOddsSnapshots = errcode.NewError(jraOddsSnapshotsBaseCode+2, "failed to delete "+jraOddsSnapshotsName)
	ErrUpdateByIDJraOddsSnapshots = errcode.NewError(jraOddsSnapshotsBaseCode+3, "failed to update "+jraOddsSnapshotsName)
	ErrGetByIDJraOddsSnapshots    = errcode.NewError(jraOddsSnapshotsBaseCode+4, "failed to get "+jraOddsSnapshotsName+" details")
	ErrListJraOddsSnapshots       = errcode.NewError(jraOddsSnapshotsBaseCode+5, "failed to list of "+jraOddsSnapshotsName)

	// error codes are globally unique, adding 1 to the previous error code
)
