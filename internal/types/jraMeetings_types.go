package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraMeetingsRequest request params
type CreateJraMeetingsRequest struct {
	RaceDayID  uint64 `json:"raceDayID" binding:""`
	VenueID  uint64 `json:"venueID" binding:""`
	MeetingNumber  uint `json:"meetingNumber" binding:""`
	DayNumber  uint `json:"dayNumber" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// UpdateJraMeetingsByIDRequest request params
type UpdateJraMeetingsByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	RaceDayID  uint64 `json:"raceDayID" binding:""`
	VenueID  uint64 `json:"venueID" binding:""`
	MeetingNumber  uint `json:"meetingNumber" binding:""`
	DayNumber  uint `json:"dayNumber" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// JraMeetingsObjDetail detail
type JraMeetingsObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	RaceDayID  uint64 `json:"raceDayID"`
	VenueID  uint64 `json:"venueID"`
	MeetingNumber  uint `json:"meetingNumber"`
	DayNumber  uint `json:"dayNumber"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
	ActiveMarker  int `json:"activeMarker"`
}


// CreateJraMeetingsReply only for api docs
type CreateJraMeetingsReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraMeetingsByIDReply only for api docs
type DeleteJraMeetingsByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraMeetingsByIDReply only for api docs
type UpdateJraMeetingsByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraMeetingsByIDReply only for api docs
type GetJraMeetingsByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraMeetings JraMeetingsObjDetail `json:"jraMeetings"`
	} `json:"data"` // return data
}

// ListJraMeetingssRequest request params
type ListJraMeetingssRequest struct {
	query.Params
}

// ListJraMeetingssReply only for api docs
type ListJraMeetingssReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraMeetingss []JraMeetingsObjDetail `json:"jraMeetingss"`
	} `json:"data"` // return data
}
