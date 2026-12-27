package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraRaceDaysRequest request params
type CreateJraRaceDaysRequest struct {
	RaceDate  *time.Time `json:"raceDate" binding:""`
	Status  string `json:"status" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// UpdateJraRaceDaysByIDRequest request params
type UpdateJraRaceDaysByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	RaceDate  *time.Time `json:"raceDate" binding:""`
	Status  string `json:"status" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// JraRaceDaysObjDetail detail
type JraRaceDaysObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	RaceDate  *time.Time `json:"raceDate"`
	Status  string `json:"status"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
	ActiveMarker  int `json:"activeMarker"`
}


// CreateJraRaceDaysReply only for api docs
type CreateJraRaceDaysReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraRaceDaysByIDReply only for api docs
type DeleteJraRaceDaysByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraRaceDaysByIDReply only for api docs
type UpdateJraRaceDaysByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraRaceDaysByIDReply only for api docs
type GetJraRaceDaysByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraRaceDays JraRaceDaysObjDetail `json:"jraRaceDays"`
	} `json:"data"` // return data
}

// ListJraRaceDayssRequest request params
type ListJraRaceDayssRequest struct {
	query.Params
}

// ListJraRaceDayssReply only for api docs
type ListJraRaceDayssReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraRaceDayss []JraRaceDaysObjDetail `json:"jraRaceDayss"`
	} `json:"data"` // return data
}
