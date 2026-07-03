package inbox

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusProcessing Status = "processing"
	StatusProcessed  Status = "processed"
	StatusFailed     Status = "failed"
)

type Event struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	EventID      uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_inbox_event_consumer"`
	ConsumerName string    `gorm:"size:255;not null;uniqueIndex:uq_inbox_event_consumer"`
	Topic        string    `gorm:"size:255;not null"`
	PartitionID  *int
	OffsetValue  *int64
	EventType    *string `gorm:"size:150"`
	Status       Status  `gorm:"size:20;not null;default:processing"`
	Attempts     int     `gorm:"not null;default:1"`
	FirstSeenAt  time.Time
	LastSeenAt   time.Time
	ProcessedAt  *time.Time
	FailedAt     *time.Time
	LastError    *string
	Payload      []byte `gorm:"type:jsonb"`
	Headers      []byte `gorm:"type:jsonb;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (Event) TableName() string {
	return "integration.inbox_events"
}

type MessageMetadata struct {
	EventID      uuid.UUID
	ConsumerName string
	Topic        string
	PartitionID  *int
	OffsetValue  *int64
	EventType    string
	Payload      []byte
	Headers      map[string]string
}
