package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraOddsQuotesRequest request params
type CreateJraOddsQuotesRequest struct {
	SnapshotID  uint64 `json:"snapshotID" binding:""`
	BetTypeCode  string `json:"betTypeCode" binding:""`
	CombinationKey  string `json:"combinationKey" binding:""`
	Selection  string `json:"selection" binding:""`
	Rank  uint `json:"rank" binding:""`
	OddsLow  string `json:"oddsLow" binding:""`
	OddsHigh  string `json:"oddsHigh" binding:""`
	Status  string `json:"status" binding:""`
}

// UpdateJraOddsQuotesByIDRequest request params
type UpdateJraOddsQuotesByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	SnapshotID  uint64 `json:"snapshotID" binding:""`
	BetTypeCode  string `json:"betTypeCode" binding:""`
	CombinationKey  string `json:"combinationKey" binding:""`
	Selection  string `json:"selection" binding:""`
	Rank  uint `json:"rank" binding:""`
	OddsLow  string `json:"oddsLow" binding:""`
	OddsHigh  string `json:"oddsHigh" binding:""`
	Status  string `json:"status" binding:""`
}

// JraOddsQuotesObjDetail detail
type JraOddsQuotesObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	SnapshotID  uint64 `json:"snapshotID"`
	BetTypeCode  string `json:"betTypeCode"`
	CombinationKey  string `json:"combinationKey"`
	Selection  string `json:"selection"`
	Rank  uint `json:"rank"`
	OddsLow  string `json:"oddsLow"`
	OddsHigh  string `json:"oddsHigh"`
	Status  string `json:"status"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
}


// CreateJraOddsQuotesReply only for api docs
type CreateJraOddsQuotesReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraOddsQuotesByIDReply only for api docs
type DeleteJraOddsQuotesByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraOddsQuotesByIDReply only for api docs
type UpdateJraOddsQuotesByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraOddsQuotesByIDReply only for api docs
type GetJraOddsQuotesByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraOddsQuotes JraOddsQuotesObjDetail `json:"jraOddsQuotes"`
	} `json:"data"` // return data
}

// ListJraOddsQuotessRequest request params
type ListJraOddsQuotessRequest struct {
	query.Params
}

// ListJraOddsQuotessReply only for api docs
type ListJraOddsQuotessReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraOddsQuotess []JraOddsQuotesObjDetail `json:"jraOddsQuotess"`
	} `json:"data"` // return data
}
