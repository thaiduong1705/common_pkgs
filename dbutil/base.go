package dbutil

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Base holds the columns shared by every model: UUID primary key and timestamps.
type Base struct {
	ID        string `gorm:"type:uuid;primaryKey;column:id"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// BeforeCreate is a GORM hook that assigns a new UUID as the ID before the row is inserted.
func (b *Base) BeforeCreate(tx *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.New().String()
	}
	return nil
}
