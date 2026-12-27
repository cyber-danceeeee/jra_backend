package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
)

type JraWin5Legs struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	RoundID      uint64 `gorm:"column:round_id;type:bigint(20) unsigned;not null" json:"roundID"`
	LegNumber    uint   `gorm:"column:leg_number;type:tinyint(4) unsigned;not null" json:"legNumber"`
	RaceID       uint64 `gorm:"column:race_id;type:bigint(20) unsigned;not null" json:"raceID"`
	ActiveMarker int    `gorm:"column:active_marker;type:tinyint(4)" json:"activeMarker"`
}

// JraWin5LegsColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraWin5LegsColumnNames = map[string]bool{
	"id":            true,
	"created_at":    true,
	"updated_at":    true,
	"deleted_at":    true,
	"round_id":      true,
	"leg_number":    true,
	"race_id":       true,
	"active_marker": true,
}


