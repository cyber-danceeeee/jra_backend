package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"gorm.io/datatypes"
)

type JraBetOrderLines struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	OrderID        uint64          `gorm:"column:order_id;type:bigint(20) unsigned;not null" json:"orderID"`
	LineNumber     uint            `gorm:"column:line_number;type:smallint(6) unsigned;not null" json:"lineNumber"`
	RaceID         uint64          `gorm:"column:race_id;type:bigint(20) unsigned" json:"raceID"`
	Win5RoundID    uint64          `gorm:"column:win5_round_id;type:bigint(20) unsigned" json:"win5RoundID"`
	BetTypeCode    string          `gorm:"column:bet_type_code;type:char(1)" json:"betTypeCode"`
	MethodCode     string          `gorm:"column:method_code;type:varchar(16)" json:"methodCode"`
	Selection      *datatypes.JSON `gorm:"column:selection;type:json;not null" json:"selection"`
	CombinationKey string          `gorm:"column:combination_key;type:varchar(128);not null" json:"combinationKey"`
	StakeYen       uint64          `gorm:"column:stake_yen;type:bigint(20) unsigned;not null" json:"stakeYen"`
	Status         string          `gorm:"column:status;type:varchar(24);not null" json:"status"`
}

// JraBetOrderLinesColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraBetOrderLinesColumnNames = map[string]bool{
	"id":              true,
	"created_at":      true,
	"updated_at":      true,
	"deleted_at":      true,
	"order_id":        true,
	"line_number":     true,
	"race_id":         true,
	"win5_round_id":   true,
	"bet_type_code":   true,
	"method_code":     true,
	"selection":       true,
	"combination_key": true,
	"stake_yen":       true,
	"status":          true,
}


