package model

import (
	"github.com/go-dev-frame/sponge/pkg/sgorm"
	"time"
)

type JraOddsSnapshots struct {
	sgorm.Model `gorm:"embedded"` // embed id and time

	RaceID     uint64     `gorm:"column:race_id;type:bigint(20) unsigned;not null" json:"raceID"`
	ObservedAt *time.Time `gorm:"column:observed_at;type:datetime(3);not null" json:"observedAt"`
	SourceKind string     `gorm:"column:source_kind;type:varchar(24);not null" json:"sourceKind"`
	SourceRef  string     `gorm:"column:source_ref;type:varchar(128);not null" json:"sourceRef"`
	Status     string     `gorm:"column:status;type:varchar(24);not null" json:"status"`
}

// JraOddsSnapshotsColumnNames Whitelist for custom query fields to prevent sql injection attacks
var JraOddsSnapshotsColumnNames = map[string]bool{
	"id":          true,
	"created_at":  true,
	"updated_at":  true,
	"deleted_at":  true,
	"race_id":     true,
	"observed_at": true,
	"source_kind": true,
	"source_ref":  true,
	"status":      true,
}


