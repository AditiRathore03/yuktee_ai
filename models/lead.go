package models

import (
	"time"

	"github.com/google/uuid"
)

type Lead struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string    `gorm:"type:varchar(100);not null"`
	Phone     string    `gorm:"type:varchar(20);not null"`
	Source    string    `gorm:"type:varchar(50);not null"`
	Intent    *string   `gorm:"type:varchar(10)"` // High / Medium / Low
	Action    *string   `gorm:"type:varchar(30)"` // assign_to_sales / retry_whatsapp / mark_unreachable
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Intent constants
const (
	IntentHigh   = "High"
	IntentMedium = "Medium"
	IntentLow    = "Low"
)

// Action constants
const (
	ActionAssignToSales  = "assign_to_sales"
	ActionRetryWhatsapp  = "retry_whatsapp"
	ActionMarkUnreachable = "mark_unreachable"
)
