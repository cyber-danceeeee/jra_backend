package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"time"
)

type JraWin5Rounds struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	RoundCode string     `gorm:"column:round_code;type:varchar(32);not null" json:"roundCode"`
	SalesDate *time.Time `gorm:"column:sales_date;type:date;not null" json:"salesDate"`
	CloseAt   *time.Time `gorm:"column:close_at;type:datetime(3);not null" json:"closeAt"`
	Status    string     `gorm:"column:status;type:varchar(24);not null" json:"status"`
	Version   uint       `gorm:"column:version;type:int(11) unsigned;default:1;not null" json:"version"`
}

// JraWin5RoundsColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraWin5RoundsColumnNames = map[string]bool{
	"id":         true,
	"created_at": true,
	"updated_at": true,
	"deleted_at": true,
	"round_code": true,
	"sales_date": true,
	"close_at":   true,
	"status":     true,
	"version":    true,
}


