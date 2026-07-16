package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Signal struct {
	ID         uuid.UUID      `gorm:"type:uuid;primaryKey"`
	LeadID     uuid.UUID      `gorm:"type:uuid;not null;index"`
	Source     string         `gorm:"type:varchar(20);not null"` // voice / whatsapp / intent
	Payload    datatypes.JSON `gorm:"type:jsonb;not null"`       // flexible signal data
	Superseded bool           `gorm:"default:false"`             // true if lost the race
	CreatedAt  time.Time
}

const (
	SourceVoice    = "voice"
	SourceWhatsapp = "whatsapp"
	SourceIntent   = "intent"
)
