package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
)

type JraMeetings struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	RaceDayID     uint64 `gorm:"column:race_day_id;type:bigint(20) unsigned;not null" json:"raceDayID"`
	VenueID       uint64 `gorm:"column:venue_id;type:bigint(20) unsigned;not null" json:"venueID"`
	MeetingNumber uint   `gorm:"column:meeting_number;type:smallint(6) unsigned;not null" json:"meetingNumber"`
	DayNumber     uint   `gorm:"column:day_number;type:smallint(6) unsigned;not null" json:"dayNumber"`
	ActiveMarker  int    `gorm:"column:active_marker;type:tinyint(4)" json:"activeMarker"`
}

// JraMeetingsColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraMeetingsColumnNames = map[string]bool{
	"id":             true,
	"created_at":     true,
	"updated_at":     true,
	"deleted_at":     true,
	"race_day_id":    true,
	"venue_id":       true,
	"meeting_number": true,
	"day_number":     true,
	"active_marker":  true,
}


