package models

import (
	"time"

	"github.com/google/uuid"
)

type StateTransition struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	LeadID     uuid.UUID `gorm:"type:uuid;not null;index"`
	FromAction *string   `gorm:"type:varchar(30)"`
	ToAction   *string   `gorm:"type:varchar(30)"`
	Reason     string    `gorm:"type:varchar(200)"`
	CreatedAt  time.Time
}
