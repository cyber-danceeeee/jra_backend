package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraBetOrdersRequest request params
type CreateJraBetOrdersRequest struct {
	UserID  uint64 `json:"userID" binding:""`
	ClientRequestID  string `json:"clientRequestID" binding:""`
	Kind  string `json:"kind" binding:""`
	Status  string `json:"status" binding:""`
	SourceSystem  string `json:"sourceSystem" binding:""`
	QuotedAt  *time.Time `json:"quotedAt" binding:""`
	SubmittedAt  *time.Time `json:"submittedAt" binding:""`
	ReceiptNumber  string `json:"receiptNumber" binding:""`
	TotalYen  uint64 `json:"totalYen" binding:""`
}

// UpdateJraBetOrdersByIDRequest request params
type UpdateJraBetOrdersByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	UserID  uint64 `json:"userID" binding:""`
	ClientRequestID  string `json:"clientRequestID" binding:""`
	Kind  string `json:"kind" binding:""`
	Status  string `json:"status" binding:""`
	SourceSystem  string `json:"sourceSystem" binding:""`
	QuotedAt  *time.Time `json:"quotedAt" binding:""`
	SubmittedAt  *time.Time `json:"submittedAt" binding:""`
	ReceiptNumber  string `json:"receiptNumber" binding:""`
	TotalYen  uint64 `json:"totalYen" binding:""`
}

// JraBetOrdersObjDetail detail
type JraBetOrdersObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	UserID  uint64 `json:"userID"`
	ClientRequestID  string `json:"clientRequestID"`
	Kind  string `json:"kind"`
	Status  string `json:"status"`
	SourceSystem  string `json:"sourceSystem"`
	QuotedAt  *time.Time `json:"quotedAt"`
	SubmittedAt  *time.Time `json:"submittedAt"`
	ReceiptNumber  string `json:"receiptNumber"`
	TotalYen  uint64 `json:"totalYen"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
}


// CreateJraBetOrdersReply only for api docs
type CreateJraBetOrdersReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraBetOrdersByIDReply only for api docs
type DeleteJraBetOrdersByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraBetOrdersByIDReply only for api docs
type UpdateJraBetOrdersByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraBetOrdersByIDReply only for api docs
type GetJraBetOrdersByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraBetOrders JraBetOrdersObjDetail `json:"jraBetOrders"`
	} `json:"data"` // return data
}

// ListJraBetOrderssRequest request params
type ListJraBetOrderssRequest struct {
	query.Params
}

// ListJraBetOrderssReply only for api docs
type ListJraBetOrderssReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraBetOrderss []JraBetOrdersObjDetail `json:"jraBetOrderss"`
	} `json:"data"` // return data
}
