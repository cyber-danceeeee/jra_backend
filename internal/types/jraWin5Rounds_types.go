package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraWin5RoundsRequest request params
type CreateJraWin5RoundsRequest struct {
	RoundCode  string `json:"roundCode" binding:""`
	SalesDate  *time.Time `json:"salesDate" binding:""`
	CloseAt  *time.Time `json:"closeAt" binding:""`
	Status  string `json:"status" binding:""`
	Version  uint `json:"version" binding:""`
}

// UpdateJraWin5RoundsByIDRequest request params
type UpdateJraWin5RoundsByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	RoundCode  string `json:"roundCode" binding:""`
	SalesDate  *time.Time `json:"salesDate" binding:""`
	CloseAt  *time.Time `json:"closeAt" binding:""`
	Status  string `json:"status" binding:""`
	Version  uint `json:"version" binding:""`
}

// JraWin5RoundsObjDetail detail
type JraWin5RoundsObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	RoundCode  string `json:"roundCode"`
	SalesDate  *time.Time `json:"salesDate"`
	CloseAt  *time.Time `json:"closeAt"`
	Status  string `json:"status"`
	Version  uint `json:"version"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
}


// CreateJraWin5RoundsReply only for api docs
type CreateJraWin5RoundsReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraWin5RoundsByIDReply only for api docs
type DeleteJraWin5RoundsByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraWin5RoundsByIDReply only for api docs
type UpdateJraWin5RoundsByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraWin5RoundsByIDReply only for api docs
type GetJraWin5RoundsByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraWin5Rounds JraWin5RoundsObjDetail `json:"jraWin5Rounds"`
	} `json:"data"` // return data
}

// ListJraWin5RoundssRequest request params
type ListJraWin5RoundssRequest struct {
	query.Params
}

// ListJraWin5RoundssReply only for api docs
type ListJraWin5RoundssReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraWin5Roundss []JraWin5RoundsObjDetail `json:"jraWin5Roundss"`
	} `json:"data"` // return data
}
