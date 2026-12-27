package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"time"
)

type JraRaceBetTypes struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	RaceID       uint64     `gorm:"column:race_id;type:bigint(20) unsigned;not null" json:"raceID"`
	BetTypeCode  string     `gorm:"column:bet_type_code;type:char(1);not null" json:"betTypeCode"`
	SaleStatus   string     `gorm:"column:sale_status;type:varchar(24);not null" json:"saleStatus"`
	MinUnitYen   uint       `gorm:"column:min_unit_yen;type:int(11) unsigned;default:100;not null" json:"minUnitYen"`
	CloseAt      *time.Time `gorm:"column:close_at;type:datetime(3)" json:"closeAt"`
	ActiveMarker int        `gorm:"column:active_marker;type:tinyint(4)" json:"activeMarker"`
}

// JraRaceBetTypesColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraRaceBetTypesColumnNames = map[string]bool{
	"id":            true,
	"created_at":    true,
	"updated_at":    true,
	"deleted_at":    true,
	"race_id":       true,
	"bet_type_code": true,
	"sale_status":   true,
	"min_unit_yen":  true,
	"close_at":      true,
	"active_marker": true,
}


