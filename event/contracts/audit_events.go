package contracts

import "github.com/google/uuid"

// AuditActivityRecordedEvent is published when an auditable action occurs in a domain service.
type AuditActivityRecordedEvent struct {
	BaseEvent
	UserID     uuid.UUID `json:"user_id"`
	UserName   string    `json:"user_name"`
	Action     string    `json:"action"`
	EntityType string    `json:"entity_type"`
	EntityID   string    `json:"entity_id"`
}
