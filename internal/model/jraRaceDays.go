package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"time"
)

type JraRaceDays struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	RaceDate     *time.Time `gorm:"column:race_date;type:date;not null" json:"raceDate"`
	Status       string     `gorm:"column:status;type:varchar(24);not null" json:"status"`
	ActiveMarker int        `gorm:"column:active_marker;type:tinyint(4)" json:"activeMarker"`
}

// JraRaceDaysColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraRaceDaysColumnNames = map[string]bool{
	"id":            true,
	"created_at":    true,
	"updated_at":    true,
	"deleted_at":    true,
	"race_date":     true,
	"status":        true,
	"active_marker": true,
}


