package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraOddsSnapshotsRequest request params
type CreateJraOddsSnapshotsRequest struct {
	RaceID  uint64 `json:"raceID" binding:""`
	ObservedAt  *time.Time `json:"observedAt" binding:""`
	SourceKind  string `json:"sourceKind" binding:""`
	SourceRef  string `json:"sourceRef" binding:""`
	Status  string `json:"status" binding:""`
}

// UpdateJraOddsSnapshotsByIDRequest request params
type UpdateJraOddsSnapshotsByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	RaceID  uint64 `json:"raceID" binding:""`
	ObservedAt  *time.Time `json:"observedAt" binding:""`
	SourceKind  string `json:"sourceKind" binding:""`
	SourceRef  string `json:"sourceRef" binding:""`
	Status  string `json:"status" binding:""`
}

// JraOddsSnapshotsObjDetail detail
type JraOddsSnapshotsObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	RaceID  uint64 `json:"raceID"`
	ObservedAt  *time.Time `json:"observedAt"`
	SourceKind  string `json:"sourceKind"`
	SourceRef  string `json:"sourceRef"`
	Status  string `json:"status"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
}


// CreateJraOddsSnapshotsReply only for api docs
type CreateJraOddsSnapshotsReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraOddsSnapshotsByIDReply only for api docs
type DeleteJraOddsSnapshotsByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraOddsSnapshotsByIDReply only for api docs
type UpdateJraOddsSnapshotsByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraOddsSnapshotsByIDReply only for api docs
type GetJraOddsSnapshotsByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraOddsSnapshots JraOddsSnapshotsObjDetail `json:"jraOddsSnapshots"`
	} `json:"data"` // return data
}

// ListJraOddsSnapshotssRequest request params
type ListJraOddsSnapshotssRequest struct {
	query.Params
}

// ListJraOddsSnapshotssReply only for api docs
type ListJraOddsSnapshotssReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraOddsSnapshotss []JraOddsSnapshotsObjDetail `json:"jraOddsSnapshotss"`
	} `json:"data"` // return data
}
