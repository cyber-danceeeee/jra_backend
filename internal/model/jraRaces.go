package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"time"
)

type JraRaces struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	MeetingID    uint64     `gorm:"column:meeting_id;type:bigint(20) unsigned;not null" json:"meetingID"`
	RaceNumber   uint       `gorm:"column:race_number;type:tinyint(4) unsigned;not null" json:"raceNumber"`
	Name         string     `gorm:"column:name;type:varchar(160);not null" json:"name"`
	Grade        string     `gorm:"column:grade;type:varchar(24)" json:"grade"`
	SalesCloseAt *time.Time `gorm:"column:sales_close_at;type:datetime(3)" json:"salesCloseAt"`
	PostTime     *time.Time `gorm:"column:post_time;type:datetime(3)" json:"postTime"`
	Status       string     `gorm:"column:status;type:varchar(24);not null" json:"status"`
	Version      uint       `gorm:"column:version;type:int(11) unsigned;default:1;not null" json:"version"`
	ActiveMarker int        `gorm:"column:active_marker;type:tinyint(4)" json:"activeMarker"`
}

// JraRacesColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraRacesColumnNames = map[string]bool{
	"id":             true,
	"created_at":     true,
	"updated_at":     true,
	"deleted_at":     true,
	"meeting_id":     true,
	"race_number":    true,
	"name":           true,
	"grade":          true,
	"sales_close_at": true,
	"post_time":      true,
	"status":         true,
	"version":        true,
	"active_marker":  true,
}


