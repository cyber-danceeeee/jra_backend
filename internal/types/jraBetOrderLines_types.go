package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraBetOrderLinesRequest request params
type CreateJraBetOrderLinesRequest struct {
	OrderID  uint64 `json:"orderID" binding:""`
	LineNumber  uint `json:"lineNumber" binding:""`
	RaceID  uint64 `json:"raceID" binding:""`
	Win5RoundID  uint64 `json:"win5RoundID" binding:""`
	BetTypeCode  string `json:"betTypeCode" binding:""`
	MethodCode  string `json:"methodCode" binding:""`
	Selection  string `json:"selection" binding:""`
	CombinationKey  string `json:"combinationKey" binding:""`
	StakeYen  uint64 `json:"stakeYen" binding:""`
	Status  string `json:"status" binding:""`
}

// UpdateJraBetOrderLinesByIDRequest request params
type UpdateJraBetOrderLinesByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	OrderID  uint64 `json:"orderID" binding:""`
	LineNumber  uint `json:"lineNumber" binding:""`
	RaceID  uint64 `json:"raceID" binding:""`
	Win5RoundID  uint64 `json:"win5RoundID" binding:""`
	BetTypeCode  string `json:"betTypeCode" binding:""`
	MethodCode  string `json:"methodCode" binding:""`
	Selection  string `json:"selection" binding:""`
	CombinationKey  string `json:"combinationKey" binding:""`
	StakeYen  uint64 `json:"stakeYen" binding:""`
	Status  string `json:"status" binding:""`
}

// JraBetOrderLinesObjDetail detail
type JraBetOrderLinesObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	OrderID  uint64 `json:"orderID"`
	LineNumber  uint `json:"lineNumber"`
	RaceID  uint64 `json:"raceID"`
	Win5RoundID  uint64 `json:"win5RoundID"`
	BetTypeCode  string `json:"betTypeCode"`
	MethodCode  string `json:"methodCode"`
	Selection  string `json:"selection"`
	CombinationKey  string `json:"combinationKey"`
	StakeYen  uint64 `json:"stakeYen"`
	Status  string `json:"status"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
}


// CreateJraBetOrderLinesReply only for api docs
type CreateJraBetOrderLinesReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraBetOrderLinesByIDReply only for api docs
type DeleteJraBetOrderLinesByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraBetOrderLinesByIDReply only for api docs
type UpdateJraBetOrderLinesByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraBetOrderLinesByIDReply only for api docs
type GetJraBetOrderLinesByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraBetOrderLines JraBetOrderLinesObjDetail `json:"jraBetOrderLines"`
	} `json:"data"` // return data
}

// ListJraBetOrderLinessRequest request params
type ListJraBetOrderLinessRequest struct {
	query.Params
}

// ListJraBetOrderLinessReply only for api docs
type ListJraBetOrderLinessReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraBetOrderLiness []JraBetOrderLinesObjDetail `json:"jraBetOrderLiness"`
	} `json:"data"` // return data
}
