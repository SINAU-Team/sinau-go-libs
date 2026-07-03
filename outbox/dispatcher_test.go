package outbox

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDecodeHeaders(t *testing.T) {
	headers, err := decodeHeaders([]byte(`{"correlation_id":"corr-123"}`))
	if err != nil {
		t.Fatalf("decodeHeaders returned error: %v", err)
	}
	if headers["correlation_id"] != "corr-123" {
		t.Fatalf("expected correlation_id corr-123, got %q", headers["correlation_id"])
	}
}

func TestEnsureStandardHeaders(t *testing.T) {
	eventID := uuid.New()
	headers := map[string]string{"event_type": "custom.override"}

	ensureStandardHeaders(headers, Event{
		EventID:      eventID,
		EventType:    "payment.payment.succeeded",
		EventVersion: "v1",
	})

	if headers["event_id"] != eventID.String() {
		t.Fatalf("expected event_id %s, got %q", eventID, headers["event_id"])
	}
	if headers["event_type"] != "custom.override" {
		t.Fatalf("expected existing event_type to be preserved, got %q", headers["event_type"])
	}
	if headers["event_version"] != "v1" {
		t.Fatalf("expected event_version v1, got %q", headers["event_version"])
	}
}

func TestNextAttemptAtUsesBackoff(t *testing.T) {
	before := time.Now().UTC()
	next := nextAttemptAt(3)
	after := time.Now().UTC().Add(10 * time.Second)

	if !next.After(before) {
		t.Fatalf("expected next attempt to be in the future, got %s", next)
	}
	if next.After(after) {
		t.Fatalf("expected next attempt within capped window, got %s", next)
	}
}
