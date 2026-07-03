package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Publisher interface {
	PublishWithHeaders(ctx context.Context, topic string, payload []byte, headers map[string]string) error
}

type Dispatcher struct {
	store             *Store
	publisher         Publisher
	lockedBy          string
	batchSize         int
	visibilityTimeout time.Duration
}

type DispatcherOption func(*Dispatcher)

func NewDispatcher(store *Store, publisher Publisher, opts ...DispatcherOption) *Dispatcher {
	d := &Dispatcher{
		store:             store,
		publisher:         publisher,
		lockedBy:          "outbox-dispatcher",
		batchSize:         50,
		visibilityTimeout: 5 * time.Minute,
	}
	for _, opt := range opts {
		opt(d)
	}
	return d
}

func WithLockedBy(lockedBy string) DispatcherOption {
	return func(d *Dispatcher) {
		if lockedBy != "" {
			d.lockedBy = lockedBy
		}
	}
}

func WithBatchSize(batchSize int) DispatcherOption {
	return func(d *Dispatcher) {
		if batchSize > 0 {
			d.batchSize = batchSize
		}
	}
}

func WithVisibilityTimeout(timeout time.Duration) DispatcherOption {
	return func(d *Dispatcher) {
		if timeout > 0 {
			d.visibilityTimeout = timeout
		}
	}
}

func (d *Dispatcher) DispatchOnce(ctx context.Context) (int, error) {
	events, err := d.store.ClaimBatch(ctx, d.batchSize, d.lockedBy, d.visibilityTimeout)
	if err != nil {
		return 0, err
	}

	published := 0
	for _, event := range events {
		headers, err := decodeHeaders(event.Headers)
		if err != nil {
			_ = d.store.MarkFailed(ctx, event.ID, err, nextAttemptAt(event.Attempts))
			continue
		}
		ensureStandardHeaders(headers, event)

		if err := d.publisher.PublishWithHeaders(ctx, event.Topic, event.Payload, headers); err != nil {
			_ = d.store.MarkFailed(ctx, event.ID, err, nextAttemptAt(event.Attempts))
			continue
		}
		if err := d.store.MarkPublished(ctx, event.ID); err != nil {
			return published, err
		}
		published++
	}
	return published, nil
}

func decodeHeaders(raw []byte) (map[string]string, error) {
	if len(raw) == 0 {
		return map[string]string{}, nil
	}
	var headers map[string]string
	if err := json.Unmarshal(raw, &headers); err != nil {
		return nil, fmt.Errorf("outbox.decodeHeaders: %w", err)
	}
	if headers == nil {
		headers = map[string]string{}
	}
	return headers, nil
}

func ensureStandardHeaders(headers map[string]string, event Event) {
	setIfMissing(headers, "event_id", event.EventID.String())
	setIfMissing(headers, "event_type", event.EventType)
	setIfMissing(headers, "event_version", event.EventVersion)
}

func setIfMissing(headers map[string]string, key, value string) {
	if value == "" {
		return
	}
	if _, ok := headers[key]; !ok {
		headers[key] = value
	}
}

func nextAttemptAt(attempts int) time.Time {
	delay := time.Duration(attempts)
	if delay < 1 {
		delay = 1
	}
	if delay > 10 {
		delay = 10
	}
	return time.Now().UTC().Add(delay * delay * time.Second)
}

func EventIDFromString(id string) (uuid.UUID, error) {
	return uuid.Parse(id)
}
