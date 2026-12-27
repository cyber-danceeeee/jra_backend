package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraBetSettlementsRequest request params
type CreateJraBetSettlementsRequest struct {
	OrderLineID  uint64 `json:"orderLineID" binding:""`
	ResultStatus  string `json:"resultStatus" binding:""`
	PayoutYen  uint64 `json:"payoutYen" binding:""`
	SettledAt  *time.Time `json:"settledAt" binding:""`
	SourceRef  string `json:"sourceRef" binding:""`
}

// UpdateJraBetSettlementsByIDRequest request params
type UpdateJraBetSettlementsByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	OrderLineID  uint64 `json:"orderLineID" binding:""`
	ResultStatus  string `json:"resultStatus" binding:""`
	PayoutYen  uint64 `json:"payoutYen" binding:""`
	SettledAt  *time.Time `json:"settledAt" binding:""`
	SourceRef  string `json:"sourceRef" binding:""`
}

// JraBetSettlementsObjDetail detail
type JraBetSettlementsObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	OrderLineID  uint64 `json:"orderLineID"`
	ResultStatus  string `json:"resultStatus"`
	PayoutYen  uint64 `json:"payoutYen"`
	SettledAt  *time.Time `json:"settledAt"`
	SourceRef  string `json:"sourceRef"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
}


// CreateJraBetSettlementsReply only for api docs
type CreateJraBetSettlementsReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraBetSettlementsByIDReply only for api docs
type DeleteJraBetSettlementsByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraBetSettlementsByIDReply only for api docs
type UpdateJraBetSettlementsByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraBetSettlementsByIDReply only for api docs
type GetJraBetSettlementsByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraBetSettlements JraBetSettlementsObjDetail `json:"jraBetSettlements"`
	} `json:"data"` // return data
}

// ListJraBetSettlementssRequest request params
type ListJraBetSettlementssRequest struct {
	query.Params
}

// ListJraBetSettlementssReply only for api docs
type ListJraBetSettlementssReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraBetSettlementss []JraBetSettlementsObjDetail `json:"jraBetSettlementss"`
	} `json:"data"` // return data
}
