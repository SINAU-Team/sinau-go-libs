package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrMissingTopic     = errors.New("outbox: topic is required")
	ErrMissingEventID   = errors.New("outbox: event_id is required")
	ErrMissingEventType = errors.New("outbox: event_type is required")
	ErrMissingPayload   = errors.New("outbox: payload is required")
)

type Store struct {
	db *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) WithTx(tx *gorm.DB) *Store {
	return &Store{db: tx}
}

func (s *Store) Enqueue(ctx context.Context, in NewEvent) (*Event, error) {
	if strings.TrimSpace(in.Topic) == "" {
		return nil, ErrMissingTopic
	}
	if in.EventID == uuid.Nil {
		return nil, ErrMissingEventID
	}
	if strings.TrimSpace(in.EventType) == "" {
		return nil, ErrMissingEventType
	}
	if len(in.Payload) == 0 {
		return nil, ErrMissingPayload
	}

	headers := in.Headers
	if headers == nil {
		headers = map[string]string{}
	}
	headersJSON, err := json.Marshal(headers)
	if err != nil {
		return nil, fmt.Errorf("outbox.Enqueue: marshal headers: %w", err)
	}

	now := time.Now().UTC()
	eventVersion := strings.TrimSpace(in.EventVersion)
	if eventVersion == "" {
		eventVersion = "v1"
	}
	maxAttempts := in.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = DefaultMaxAttempts
	}
	nextAttemptAt := in.NextAttemptAt
	if nextAttemptAt.IsZero() {
		nextAttemptAt = now
	}

	var aggregateType *string
	if strings.TrimSpace(in.AggregateType) != "" {
		v := strings.TrimSpace(in.AggregateType)
		aggregateType = &v
	}

	row := &Event{
		ID:            uuid.New(),
		Topic:         strings.TrimSpace(in.Topic),
		EventID:       in.EventID,
		EventType:     strings.TrimSpace(in.EventType),
		EventVersion:  eventVersion,
		AggregateType: aggregateType,
		AggregateID:   in.AggregateID,
		Payload:       in.Payload,
		Headers:       headersJSON,
		Status:        StatusPending,
		MaxAttempts:   maxAttempts,
		NextAttemptAt: nextAttemptAt,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
		return nil, fmt.Errorf("outbox.Enqueue: create: %w", err)
	}
	return row, nil
}

func (s *Store) ClaimBatch(ctx context.Context, limit int, lockedBy string, visibilityTimeout time.Duration) ([]Event, error) {
	if limit <= 0 {
		return []Event{}, nil
	}
	if strings.TrimSpace(lockedBy) == "" {
		lockedBy = "outbox-dispatcher"
	}
	if visibilityTimeout <= 0 {
		visibilityTimeout = 5 * time.Minute
	}

	var rows []Event
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Raw(`
			UPDATE integration.outbox_events
			SET
				status = 'processing',
				locked_at = NOW(),
				locked_by = ?,
				attempts = attempts + 1,
				updated_at = NOW()
			WHERE id IN (
				SELECT id
				FROM integration.outbox_events
				WHERE status IN ('pending', 'failed')
				  AND attempts < max_attempts
				  AND next_attempt_at <= NOW()
				  AND (locked_at IS NULL OR locked_at < NOW() - (? * INTERVAL '1 second'))
				ORDER BY created_at ASC
				LIMIT ?
				FOR UPDATE SKIP LOCKED
			)
			RETURNING *
		`, lockedBy, int(visibilityTimeout.Seconds()), limit).Scan(&rows).Error
	})
	if err != nil {
		return nil, fmt.Errorf("outbox.ClaimBatch: %w", err)
	}
	return rows, nil
}

func (s *Store) MarkPublished(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	err := s.db.WithContext(ctx).
		Model(&Event{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":       StatusPublished,
			"published_at": now,
			"locked_at":    nil,
			"locked_by":    nil,
			"last_error":   nil,
			"updated_at":   now,
		}).Error
	if err != nil {
		return fmt.Errorf("outbox.MarkPublished: %w", err)
	}
	return nil
}

func (s *Store) MarkFailed(ctx context.Context, id uuid.UUID, publishErr error, nextAttemptAt time.Time) error {
	now := time.Now().UTC()
	if nextAttemptAt.IsZero() {
		nextAttemptAt = now.Add(time.Minute)
	}
	errText := ""
	if publishErr != nil {
		errText = publishErr.Error()
	}
	err := s.db.WithContext(ctx).
		Model(&Event{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":          StatusFailed,
			"next_attempt_at": nextAttemptAt,
			"locked_at":       nil,
			"locked_by":       nil,
			"last_error":      errText,
			"updated_at":      now,
		}).Error
	if err != nil {
		return fmt.Errorf("outbox.MarkFailed: %w", err)
	}
	return nil
}
