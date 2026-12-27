package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"time"
)

type JraBetOrders struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	UserID          uint64     `gorm:"column:user_id;type:bigint(20) unsigned;not null" json:"userID"`
	ClientRequestID string     `gorm:"column:client_request_id;type:varchar(80);not null" json:"clientRequestID"`
	Kind            string     `gorm:"column:kind;type:varchar(24);not null" json:"kind"`
	Status          string     `gorm:"column:status;type:varchar(24);not null" json:"status"`
	SourceSystem    string     `gorm:"column:source_system;type:varchar(24);default:local;not null" json:"sourceSystem"`
	QuotedAt        *time.Time `gorm:"column:quoted_at;type:datetime(3)" json:"quotedAt"`
	SubmittedAt     *time.Time `gorm:"column:submitted_at;type:datetime(3)" json:"submittedAt"`
	ReceiptNumber   string     `gorm:"column:receipt_number;type:varchar(64)" json:"receiptNumber"`
	TotalYen        uint64     `gorm:"column:total_yen;type:bigint(20) unsigned;default:0;not null" json:"totalYen"`
}

// JraBetOrdersColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraBetOrdersColumnNames = map[string]bool{
	"id":                true,
	"created_at":        true,
	"updated_at":        true,
	"deleted_at":        true,
	"user_id":           true,
	"client_request_id": true,
	"kind":              true,
	"status":            true,
	"source_system":     true,
	"quoted_at":         true,
	"submitted_at":      true,
	"receipt_number":    true,
	"total_yen":         true,
}


