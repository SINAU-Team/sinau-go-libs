package contracts

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewBaseEventWithOptions(t *testing.T) {
	schoolID := uuid.New()

	event := NewBaseEventWithOptions(
		EventTypePaymentSucceeded,
		"corr-123",
		&schoolID,
		WithCausationID("cause-123"),
		WithSagaID("saga-123"),
	)

	if event.EventID == "" {
		t.Fatal("expected event_id to be set")
	}
	if event.EventVersion != EventVersionV1 {
		t.Fatalf("expected version v1, got %s", event.EventVersion)
	}
	if event.CorrelationID != "corr-123" {
		t.Fatalf("expected correlation_id corr-123, got %q", event.CorrelationID)
	}
	if event.CausationID != "cause-123" {
		t.Fatalf("expected causation_id cause-123, got %q", event.CausationID)
	}
	if event.SagaID != "saga-123" {
		t.Fatalf("expected saga_id saga-123, got %q", event.SagaID)
	}
	if event.SchoolID == nil || *event.SchoolID != schoolID {
		t.Fatalf("expected school_id %s, got %v", schoolID, event.SchoolID)
	}
}

func TestEnsureEventType(t *testing.T) {
	if err := EnsureEventType(EventTypeCBTAttemptSubmitted, EventTypeCBTAttemptSubmitted); err != nil {
		t.Fatalf("expected matching event type to pass, got %v", err)
	}
	if err := EnsureEventType(EventTypeCBTAttemptStarted, EventTypeCBTAttemptSubmitted); err == nil {
		t.Fatal("expected mismatched event type to fail")
	}
}
