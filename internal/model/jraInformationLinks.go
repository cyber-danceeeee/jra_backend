package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"time"
)

type JraInformationLinks struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	SectionKey   string          `gorm:"column:section_key;type:varchar(80);not null" json:"sectionKey"`
	LinkKey      string          `gorm:"column:link_key;type:varchar(80);not null" json:"linkKey"`
	Label        string          `gorm:"column:label;type:varchar(160);not null" json:"label"`
	TargetURL    string          `gorm:"column:target_url;type:varchar(2048);not null" json:"targetURL"`
	OpensNewTab  *sgorm.TinyBool `gorm:"column:opens_new_tab;type:tinyint(1);default:0;not null" json:"opensNewTab"`
	SortOrder    uint            `gorm:"column:sort_order;type:int(11) unsigned;default:0;not null" json:"sortOrder"`
	ActiveFrom   *time.Time      `gorm:"column:active_from;type:datetime(3)" json:"activeFrom"`
	ActiveTo     *time.Time      `gorm:"column:active_to;type:datetime(3)" json:"activeTo"`
	ActiveMarker int             `gorm:"column:active_marker;type:tinyint(4)" json:"activeMarker"`
}

// JraInformationLinksColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraInformationLinksColumnNames = map[string]bool{
	"id":            true,
	"created_at":    true,
	"updated_at":    true,
	"deleted_at":    true,
	"section_key":   true,
	"link_key":      true,
	"label":         true,
	"target_url":    true,
	"opens_new_tab": true,
	"sort_order":    true,
	"active_from":   true,
	"active_to":     true,
	"active_marker": true,
}


