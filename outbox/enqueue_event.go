package outbox

import (
	"context"
	"encoding/json"

	"github.com/SINAU-Team/sinau/libs/event/contracts"
	"github.com/google/uuid"
)

// EnqueueEvent serializes an event contract into the outbox within the current transaction.
func (s *Store) EnqueueEvent(ctx context.Context, topic string, event interface{}, payload []byte, aggregateType string, aggregateID *uuid.UUID) (*Event, error) {
	var base contracts.BaseEvent
	switch e := event.(type) {
	case contracts.BaseEvent:
		base = e
	default:
		// try to extract embedded BaseEvent via JSON round-trip
		b, _ := json.Marshal(event)
		var wrapper struct {
			contracts.BaseEvent
		}
		_ = json.Unmarshal(b, &wrapper)
		base = wrapper.BaseEvent
	}

	headers := map[string]string{
		"event_id":       base.EventID,
		"event_type":     base.EventType,
		"event_version":  string(base.EventVersion),
		"correlation_id": base.CorrelationID,
	}
	if base.CausationID != "" {
		headers["causation_id"] = base.CausationID
	}
	if base.SagaID != "" {
		headers["saga_id"] = base.SagaID
	}
	if base.SchoolID != nil {
		headers["school_id"] = base.SchoolID.String()
	}

	eventID, err := uuid.Parse(base.EventID)
	if err != nil {
		eventID = uuid.New()
	}

	return s.Enqueue(ctx, NewEvent{
		Topic:         topic,
		EventID:       eventID,
		EventType:     base.EventType,
		EventVersion:  string(base.EventVersion),
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		Payload:       payload,
		Headers:       headers,
	})
}
