package outbox

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusProcessing Status = "processing"
	StatusPublished  Status = "published"
	StatusFailed     Status = "failed"
)

const DefaultMaxAttempts = 10

type Event struct {
	ID            uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Topic         string     `gorm:"size:255;not null"`
	EventID       uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex"`
	EventType     string     `gorm:"size:150;not null"`
	EventVersion  string     `gorm:"size:20;not null;default:v1"`
	AggregateType *string    `gorm:"size:100"`
	AggregateID   *uuid.UUID `gorm:"type:uuid"`
	Payload       []byte     `gorm:"type:jsonb;not null"`
	Headers       []byte     `gorm:"type:jsonb;not null"`
	Status        Status     `gorm:"size:20;not null;default:pending"`
	Attempts      int        `gorm:"not null;default:0"`
	MaxAttempts   int        `gorm:"not null;default:10"`
	NextAttemptAt time.Time  `gorm:"not null"`
	LockedAt      *time.Time
	LockedBy      *string `gorm:"size:100"`
	PublishedAt   *time.Time
	LastError     *string
	CreatedAt     time.Time `gorm:"not null"`
	UpdatedAt     time.Time `gorm:"not null"`
}

func (Event) TableName() string {
	return "integration.outbox_events"
}

type NewEvent struct {
	Topic         string
	EventID       uuid.UUID
	EventType     string
	EventVersion  string
	AggregateType string
	AggregateID   *uuid.UUID
	Payload       []byte
	Headers       map[string]string
	MaxAttempts   int
	NextAttemptAt time.Time
}
