package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraRunnersRequest request params
type CreateJraRunnersRequest struct {
	RaceID  uint64 `json:"raceID" binding:""`
	HorseNumber  uint `json:"horseNumber" binding:""`
	FrameNumber  uint `json:"frameNumber" binding:""`
	HorseName  string `json:"horseName" binding:""`
	Status  string `json:"status" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// UpdateJraRunnersByIDRequest request params
type UpdateJraRunnersByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	RaceID  uint64 `json:"raceID" binding:""`
	HorseNumber  uint `json:"horseNumber" binding:""`
	FrameNumber  uint `json:"frameNumber" binding:""`
	HorseName  string `json:"horseName" binding:""`
	Status  string `json:"status" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// JraRunnersObjDetail detail
type JraRunnersObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	RaceID  uint64 `json:"raceID"`
	HorseNumber  uint `json:"horseNumber"`
	FrameNumber  uint `json:"frameNumber"`
	HorseName  string `json:"horseName"`
	Status  string `json:"status"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
	ActiveMarker  int `json:"activeMarker"`
}


// CreateJraRunnersReply only for api docs
type CreateJraRunnersReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraRunnersByIDReply only for api docs
type DeleteJraRunnersByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraRunnersByIDReply only for api docs
type UpdateJraRunnersByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraRunnersByIDReply only for api docs
type GetJraRunnersByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraRunners JraRunnersObjDetail `json:"jraRunners"`
	} `json:"data"` // return data
}

// ListJraRunnerssRequest request params
type ListJraRunnerssRequest struct {
	query.Params
}

// ListJraRunnerssReply only for api docs
type ListJraRunnerssReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraRunnerss []JraRunnersObjDetail `json:"jraRunnerss"`
	} `json:"data"` // return data
}
