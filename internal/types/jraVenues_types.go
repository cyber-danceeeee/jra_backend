package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraVenuesRequest request params
type CreateJraVenuesRequest struct {
	Code  string `json:"code" binding:""`
	Name  string `json:"name" binding:""`
	Region  string `json:"region" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// UpdateJraVenuesByIDRequest request params
type UpdateJraVenuesByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	Code  string `json:"code" binding:""`
	Name  string `json:"name" binding:""`
	Region  string `json:"region" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// JraVenuesObjDetail detail
type JraVenuesObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	Code  string `json:"code"`
	Name  string `json:"name"`
	Region  string `json:"region"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
	ActiveMarker  int `json:"activeMarker"`
}


// CreateJraVenuesReply only for api docs
type CreateJraVenuesReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraVenuesByIDReply only for api docs
type DeleteJraVenuesByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraVenuesByIDReply only for api docs
type UpdateJraVenuesByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraVenuesByIDReply only for api docs
type GetJraVenuesByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraVenues JraVenuesObjDetail `json:"jraVenues"`
	} `json:"data"` // return data
}

// ListJraVenuessRequest request params
type ListJraVenuessRequest struct {
	query.Params
}

// ListJraVenuessReply only for api docs
type ListJraVenuessReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraVenuess []JraVenuesObjDetail `json:"jraVenuess"`
	} `json:"data"` // return data
}
