package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
)

type JraVenues struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	Code         string `gorm:"column:code;type:varchar(16);not null" json:"code"`
	Name         string `gorm:"column:name;type:varchar(80);not null" json:"name"`
	Region       string `gorm:"column:region;type:varchar(40)" json:"region"`
	ActiveMarker int    `gorm:"column:active_marker;type:tinyint(4)" json:"activeMarker"`
}

// JraVenuesColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraVenuesColumnNames = map[string]bool{
	"id":            true,
	"created_at":    true,
	"updated_at":    true,
	"deleted_at":    true,
	"code":          true,
	"name":          true,
	"region":        true,
	"active_marker": true,
}


