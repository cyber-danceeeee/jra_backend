package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraWin5LegsRequest request params
type CreateJraWin5LegsRequest struct {
	RoundID  uint64 `json:"roundID" binding:""`
	LegNumber  uint `json:"legNumber" binding:""`
	RaceID  uint64 `json:"raceID" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// UpdateJraWin5LegsByIDRequest request params
type UpdateJraWin5LegsByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	RoundID  uint64 `json:"roundID" binding:""`
	LegNumber  uint `json:"legNumber" binding:""`
	RaceID  uint64 `json:"raceID" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// JraWin5LegsObjDetail detail
type JraWin5LegsObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	RoundID  uint64 `json:"roundID"`
	LegNumber  uint `json:"legNumber"`
	RaceID  uint64 `json:"raceID"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
	ActiveMarker  int `json:"activeMarker"`
}


// CreateJraWin5LegsReply only for api docs
type CreateJraWin5LegsReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraWin5LegsByIDReply only for api docs
type DeleteJraWin5LegsByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraWin5LegsByIDReply only for api docs
type UpdateJraWin5LegsByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraWin5LegsByIDReply only for api docs
type GetJraWin5LegsByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraWin5Legs JraWin5LegsObjDetail `json:"jraWin5Legs"`
	} `json:"data"` // return data
}

// ListJraWin5LegssRequest request params
type ListJraWin5LegssRequest struct {
	query.Params
}

// ListJraWin5LegssReply only for api docs
type ListJraWin5LegssReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraWin5Legss []JraWin5LegsObjDetail `json:"jraWin5Legss"`
	} `json:"data"` // return data
}
