package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"time"
)

type JraBetSettlements struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	OrderLineID  uint64     `gorm:"column:order_line_id;type:bigint(20) unsigned;not null" json:"orderLineID"`
	ResultStatus string     `gorm:"column:result_status;type:varchar(24);not null" json:"resultStatus"`
	PayoutYen    uint64     `gorm:"column:payout_yen;type:bigint(20) unsigned;default:0;not null" json:"payoutYen"`
	SettledAt    *time.Time `gorm:"column:settled_at;type:datetime(3)" json:"settledAt"`
	SourceRef    string     `gorm:"column:source_ref;type:varchar(128)" json:"sourceRef"`
}

// JraBetSettlementsColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraBetSettlementsColumnNames = map[string]bool{
	"id":            true,
	"created_at":    true,
	"updated_at":    true,
	"deleted_at":    true,
	"order_line_id": true,
	"result_status": true,
	"payout_yen":    true,
	"settled_at":    true,
	"source_ref":    true,
}


