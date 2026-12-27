package types

import (
	"time"

	"github.com/go-dev-frame/sponge/pkg/sgorm/query"
)

var _ time.Time

// Tip: suggested filling in the binding rules https://github.com/go-playground/validator in request struct fields tag.


// CreateJraInformationLinksRequest request params
type CreateJraInformationLinksRequest struct {
	SectionKey  string `json:"sectionKey" binding:""`
	LinkKey  string `json:"linkKey" binding:""`
	Label  string `json:"label" binding:""`
	TargetURL  string `json:"targetURL" binding:""`
	OpensNewTab  *bool `json:"opensNewTab" binding:""`
	SortOrder  uint `json:"sortOrder" binding:""`
	ActiveFrom  *time.Time `json:"activeFrom" binding:""`
	ActiveTo  *time.Time `json:"activeTo" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// UpdateJraInformationLinksByIDRequest request params
type UpdateJraInformationLinksByIDRequest struct {
	ID uint64 `json:"id" binding:""` // uint64 id

	SectionKey  string `json:"sectionKey" binding:""`
	LinkKey  string `json:"linkKey" binding:""`
	Label  string `json:"label" binding:""`
	TargetURL  string `json:"targetURL" binding:""`
	OpensNewTab  *bool `json:"opensNewTab" binding:""`
	SortOrder  uint `json:"sortOrder" binding:""`
	ActiveFrom  *time.Time `json:"activeFrom" binding:""`
	ActiveTo  *time.Time `json:"activeTo" binding:""`
	ActiveMarker  int `json:"activeMarker" binding:""`
}

// JraInformationLinksObjDetail detail
type JraInformationLinksObjDetail struct {
	ID uint64 `json:"id"` // convert to uint64 id

	SectionKey  string `json:"sectionKey"`
	LinkKey  string `json:"linkKey"`
	Label  string `json:"label"`
	TargetURL  string `json:"targetURL"`
	OpensNewTab  *bool `json:"opensNewTab"`
	SortOrder  uint `json:"sortOrder"`
	ActiveFrom  *time.Time `json:"activeFrom"`
	ActiveTo  *time.Time `json:"activeTo"`
	CreatedAt  *time.Time `json:"createdAt"`
	UpdatedAt  *time.Time `json:"updatedAt"`
	ActiveMarker  int `json:"activeMarker"`
}


// CreateJraInformationLinksReply only for api docs
type CreateJraInformationLinksReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		ID uint64 `json:"id"` // id
	} `json:"data"` // return data
}

// DeleteJraInformationLinksByIDReply only for api docs
type DeleteJraInformationLinksByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// UpdateJraInformationLinksByIDReply only for api docs
type UpdateJraInformationLinksByIDReply struct {
	Code int      `json:"code"` // return code
	Msg  string   `json:"msg"`  // return information description
	Data struct{} `json:"data"` // return data
}

// GetJraInformationLinksByIDReply only for api docs
type GetJraInformationLinksByIDReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraInformationLinks JraInformationLinksObjDetail `json:"jraInformationLinks"`
	} `json:"data"` // return data
}

// ListJraInformationLinkssRequest request params
type ListJraInformationLinkssRequest struct {
	query.Params
}

// ListJraInformationLinkssReply only for api docs
type ListJraInformationLinkssReply struct {
	Code int    `json:"code"` // return code
	Msg  string `json:"msg"`  // return information description
	Data struct {
		JraInformationLinkss []JraInformationLinksObjDetail `json:"jraInformationLinkss"`
	} `json:"data"` // return data
}
