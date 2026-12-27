package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraUsersRequest request params
type CreateJraUsersRequest struct {
	ExternalRef  string `json:"externalRef" binding:""`
	DisplayName  string `json:"displayName" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// UpdateJraUsersByIDRequest request params
type UpdateJraUsersByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	ExternalRef  string `json:"externalRef" binding:""`
	DisplayName  string `json:"displayName" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// JraUsersObjDetail detail
type JraUsersObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	ExternalRef  string `json:"externalRef"`
	DisplayName  string `json:"displayName"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
	ActiveMarker  int `json:"activeMarker"`
}


// CreateJraUsersReply only for api docs
type CreateJraUsersReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraUsersByIDReply only for api docs
type DeleteJraUsersByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraUsersByIDReply only for api docs
type UpdateJraUsersByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraUsersByIDReply only for api docs
type GetJraUsersByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraUsers JraUsersObjDetail `json:"jraUsers"`
	} `json:"data"` // return data
}

// ListJraUserssRequest request params
type ListJraUserssRequest struct {
	query.Params
}

// ListJraUserssReply only for api docs
type ListJraUserssReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraUserss []JraUsersObjDetail `json:"jraUserss"`
	} `json:"data"` // return data
}
