package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraRaceBetTypesRequest request params
type CreateJraRaceBetTypesRequest struct {
	RaceID  uint64 `json:"raceID" binding:""`
	BetTypeCode  string `json:"betTypeCode" binding:""`
	SaleStatus  string `json:"saleStatus" binding:""`
	MinUnitYen  uint `json:"minUnitYen" binding:""`
	CloseAt  *time.Time `json:"closeAt" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// UpdateJraRaceBetTypesByIDRequest request params
type UpdateJraRaceBetTypesByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	RaceID  uint64 `json:"raceID" binding:""`
	BetTypeCode  string `json:"betTypeCode" binding:""`
	SaleStatus  string `json:"saleStatus" binding:""`
	MinUnitYen  uint `json:"minUnitYen" binding:""`
	CloseAt  *time.Time `json:"closeAt" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// JraRaceBetTypesObjDetail detail
type JraRaceBetTypesObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	RaceID  uint64 `json:"raceID"`
	BetTypeCode  string `json:"betTypeCode"`
	SaleStatus  string `json:"saleStatus"`
	MinUnitYen  uint `json:"minUnitYen"`
	CloseAt  *time.Time `json:"closeAt"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
	ActiveMarker  int `json:"activeMarker"`
}


// CreateJraRaceBetTypesReply only for api docs
type CreateJraRaceBetTypesReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraRaceBetTypesByIDReply only for api docs
type DeleteJraRaceBetTypesByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraRaceBetTypesByIDReply only for api docs
type UpdateJraRaceBetTypesByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraRaceBetTypesByIDReply only for api docs
type GetJraRaceBetTypesByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraRaceBetTypes JraRaceBetTypesObjDetail `json:"jraRaceBetTypes"`
	} `json:"data"` // return data
}

// ListJraRaceBetTypessRequest request params
type ListJraRaceBetTypessRequest struct {
	query.Params
}

// ListJraRaceBetTypessReply only for api docs
type ListJraRaceBetTypessReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraRaceBetTypess []JraRaceBetTypesObjDetail `json:"jraRaceBetTypess"`
	} `json:"data"` // return data
}
