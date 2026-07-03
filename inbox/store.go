package inbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrMissingEventID      = errors.New("inbox: event_id is required")
	ErrMissingConsumerName = errors.New("inbox: consumer_name is required")
	ErrMissingTopic        = errors.New("inbox: topic is required")
)

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) IsProcessed(ctx context.Context, eventID uuid.UUID, consumerName string) (bool, error) {
	if eventID == uuid.Nil {
		return false, ErrMissingEventID
	}
	if strings.TrimSpace(consumerName) == "" {
		return false, ErrMissingConsumerName
	}

	var count int64
	err := s.db.WithContext(ctx).
		Model(&Event{}).
		Where("event_id = ? AND consumer_name = ? AND status = ?", eventID, strings.TrimSpace(consumerName), StatusProcessed).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("inbox.IsProcessed: %w", err)
	}
	return count > 0, nil
}

func (s *Store) MarkProcessing(ctx context.Context, meta MessageMetadata) error {
	if err := validateMetadata(meta); err != nil {
		return err
	}

	headers := meta.Headers
	if headers == nil {
		headers = map[string]string{}
	}
	headersJSON, err := json.Marshal(headers)
	if err != nil {
		return fmt.Errorf("inbox.MarkProcessing: marshal headers: %w", err)
	}

	now := time.Now().UTC()
	var eventType *string
	if strings.TrimSpace(meta.EventType) != "" {
		v := strings.TrimSpace(meta.EventType)
		eventType = &v
	}

	row := Event{
		ID:           uuid.New(),
		EventID:      meta.EventID,
		ConsumerName: strings.TrimSpace(meta.ConsumerName),
		Topic:        strings.TrimSpace(meta.Topic),
		PartitionID:  meta.PartitionID,
		OffsetValue:  meta.OffsetValue,
		EventType:    eventType,
		Status:       StatusProcessing,
		Attempts:     1,
		FirstSeenAt:  now,
		LastSeenAt:   now,
		Payload:      meta.Payload,
		Headers:      headersJSON,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err = s.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "event_id"},
				{Name: "consumer_name"},
			},
			DoUpdates: clause.Assignments(map[string]interface{}{
				"status":       StatusProcessing,
				"attempts":     gorm.Expr("integration.inbox_events.attempts + 1"),
				"last_seen_at": now,
				"failed_at":    nil,
				"last_error":   nil,
				"payload":      meta.Payload,
				"headers":      headersJSON,
				"updated_at":   now,
			}),
		}).
		Create(&row).Error
	if err != nil {
		return fmt.Errorf("inbox.MarkProcessing: upsert: %w", err)
	}
	return nil
}

func (s *Store) MarkProcessed(ctx context.Context, eventID uuid.UUID, consumerName string) error {
	if eventID == uuid.Nil {
		return ErrMissingEventID
	}
	if strings.TrimSpace(consumerName) == "" {
		return ErrMissingConsumerName
	}

	now := time.Now().UTC()
	err := s.db.WithContext(ctx).
		Model(&Event{}).
		Where("event_id = ? AND consumer_name = ?", eventID, strings.TrimSpace(consumerName)).
		Updates(map[string]interface{}{
			"status":       StatusProcessed,
			"processed_at": now,
			"failed_at":    nil,
			"last_error":   nil,
			"last_seen_at": now,
			"updated_at":   now,
		}).Error
	if err != nil {
		return fmt.Errorf("inbox.MarkProcessed: %w", err)
	}
	return nil
}

func (s *Store) MarkFailed(ctx context.Context, eventID uuid.UUID, consumerName string, handlerErr error) error {
	if eventID == uuid.Nil {
		return ErrMissingEventID
	}
	if strings.TrimSpace(consumerName) == "" {
		return ErrMissingConsumerName
	}

	now := time.Now().UTC()
	errText := ""
	if handlerErr != nil {
		errText = handlerErr.Error()
	}

	err := s.db.WithContext(ctx).
		Model(&Event{}).
		Where("event_id = ? AND consumer_name = ?", eventID, strings.TrimSpace(consumerName)).
		Updates(map[string]interface{}{
			"status":       StatusFailed,
			"failed_at":    now,
			"last_error":   errText,
			"last_seen_at": now,
			"updated_at":   now,
		}).Error
	if err != nil {
		return fmt.Errorf("inbox.MarkFailed: %w", err)
	}
	return nil
}

func validateMetadata(meta MessageMetadata) error {
	if meta.EventID == uuid.Nil {
		return ErrMissingEventID
	}
	if strings.TrimSpace(meta.ConsumerName) == "" {
		return ErrMissingConsumerName
	}
	if strings.TrimSpace(meta.Topic) == "" {
		return ErrMissingTopic
	}
	return nil
}
