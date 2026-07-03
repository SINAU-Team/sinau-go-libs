package inbox

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestValidateMetadataRequiresEventID(t *testing.T) {
	err := validateMetadata(MessageMetadata{
		ConsumerName: "consumer",
		Topic:        "topic",
	})
	if !errors.Is(err, ErrMissingEventID) {
		t.Fatalf("expected ErrMissingEventID, got %v", err)
	}
}

func TestValidateMetadataRequiresConsumerName(t *testing.T) {
	err := validateMetadata(MessageMetadata{
		EventID: uuid.New(),
		Topic:   "topic",
	})
	if !errors.Is(err, ErrMissingConsumerName) {
		t.Fatalf("expected ErrMissingConsumerName, got %v", err)
	}
}

func TestValidateMetadataRequiresTopic(t *testing.T) {
	err := validateMetadata(MessageMetadata{
		EventID:      uuid.New(),
		ConsumerName: "consumer",
	})
	if !errors.Is(err, ErrMissingTopic) {
		t.Fatalf("expected ErrMissingTopic, got %v", err)
	}
}

func TestValidateMetadataAcceptsValidInput(t *testing.T) {
	err := validateMetadata(MessageMetadata{
		EventID:      uuid.New(),
		ConsumerName: "consumer",
		Topic:        "topic",
	})
	if err != nil {
		t.Fatalf("expected valid metadata, got %v", err)
	}
}
