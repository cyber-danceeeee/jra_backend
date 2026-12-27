package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
)

type JraOddsQuotes struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	SnapshotID     uint64           `gorm:"column:snapshot_id;type:bigint(20) unsigned;not null" json:"snapshotID"`
	BetTypeCode    string           `gorm:"column:bet_type_code;type:char(1);not null" json:"betTypeCode"`
	CombinationKey string           `gorm:"column:combination_key;type:varchar(128);not null" json:"combinationKey"`
	Selection      *datatypes.JSON  `gorm:"column:selection;type:json;not null" json:"selection"`
	Rank           uint             `gorm:"column:rank;type:smallint(6) unsigned" json:"rank"`
	OddsLow        *decimal.Decimal `gorm:"column:odds_low;type:decimal(12,3)" json:"oddsLow"`
	OddsHigh       *decimal.Decimal `gorm:"column:odds_high;type:decimal(12,3)" json:"oddsHigh"`
	Status         string           `gorm:"column:status;type:varchar(24);not null" json:"status"`
}

// JraOddsQuotesColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraOddsQuotesColumnNames = map[string]bool{
	"id":              true,
	"created_at":      true,
	"updated_at":      true,
	"deleted_at":      true,
	"snapshot_id":     true,
	"bet_type_code":   true,
	"combination_key": true,
	"selection":       true,
	"rank":            true,
	"odds_low":        true,
	"odds_high":       true,
	"status":          true,
}


