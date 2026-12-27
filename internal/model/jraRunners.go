package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
)

type JraRunners struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	RaceID       uint64 `gorm:"column:race_id;type:bigint(20) unsigned;not null" json:"raceID"`
	HorseNumber  uint   `gorm:"column:horse_number;type:tinyint(4) unsigned;not null" json:"horseNumber"`
	FrameNumber  uint   `gorm:"column:frame_number;type:tinyint(4) unsigned;not null" json:"frameNumber"`
	HorseName    string `gorm:"column:horse_name;type:varchar(160);not null" json:"horseName"`
	Status       string `gorm:"column:status;type:varchar(24);not null" json:"status"`
	ActiveMarker int    `gorm:"column:active_marker;type:tinyint(4)" json:"activeMarker"`
}

// JraRunnersColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraRunnersColumnNames = map[string]bool{
	"id":            true,
	"created_at":    true,
	"updated_at":    true,
	"deleted_at":    true,
	"race_id":       true,
	"horse_number":  true,
	"frame_number":  true,
	"horse_name":    true,
	"status":        true,
	"active_marker": true,
}


