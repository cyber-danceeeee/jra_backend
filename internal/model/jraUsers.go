package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
)

type JraUsers struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	ExternalRef  string `gorm:"column:external_ref;type:varchar(128)" json:"externalRef"`
	DisplayName  string `gorm:"column:display_name;type:varchar(160);not null" json:"displayName"`
	ActiveMarker int    `gorm:"column:active_marker;type:tinyint(4)" json:"activeMarker"`
}

// JraUsersColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraUsersColumnNames = map[string]bool{
	"id":            true,
	"created_at":    true,
	"updated_at":    true,
	"deleted_at":    true,
	"external_ref":  true,
	"display_name":  true,
	"active_marker": true,
}


