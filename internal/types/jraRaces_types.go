package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraRacesRequest request params
type CreateJraRacesRequest struct {
	MeetingID  uint64 `json:"meetingID" binding:""`
	RaceNumber  uint `json:"raceNumber" binding:""`
	Name  string `json:"name" binding:""`
	Grade  string `json:"grade" binding:""`
	SalesCloseAt  *time.Time `json:"salesCloseAt" binding:""`
	PostTime  *time.Time `json:"postTime" binding:""`
	Status  string `json:"status" binding:""`
	Version  uint `json:"version" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// UpdateJraRacesByIDRequest request params
type UpdateJraRacesByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	MeetingID  uint64 `json:"meetingID" binding:""`
	RaceNumber  uint `json:"raceNumber" binding:""`
	Name  string `json:"name" binding:""`
	Grade  string `json:"grade" binding:""`
	SalesCloseAt  *time.Time `json:"salesCloseAt" binding:""`
	PostTime  *time.Time `json:"postTime" binding:""`
	Status  string `json:"status" binding:""`
	Version  uint `json:"version" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// JraRacesObjDetail detail
type JraRacesObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	MeetingID  uint64 `json:"meetingID"`
	RaceNumber  uint `json:"raceNumber"`
	Name  string `json:"name"`
	Grade  string `json:"grade"`
	SalesCloseAt  *time.Time `json:"salesCloseAt"`
	PostTime  *time.Time `json:"postTime"`
	Status  string `json:"status"`
	Version  uint `json:"version"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
	ActiveMarker  int `json:"activeMarker"`
}


// CreateJraRacesReply only for api docs
type CreateJraRacesReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraRacesByIDReply only for api docs
type DeleteJraRacesByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraRacesByIDReply only for api docs
type UpdateJraRacesByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraRacesByIDReply only for api docs
type GetJraRacesByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraRaces JraRacesObjDetail `json:"jraRaces"`
	} `json:"data"` // return data
}

// ListJraRacessRequest request params
type ListJraRacessRequest struct {
	query.Params
}

// ListJraRacessReply only for api docs
type ListJraRacessReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraRacess []JraRacesObjDetail `json:"jraRacess"`
	} `json:"data"` // return data
}
