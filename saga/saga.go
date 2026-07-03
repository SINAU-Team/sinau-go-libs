// Package saga implements a lightweight choreography-based saga state machine
// backed by Redis. Each saga instance tracks the progress of a distributed
// multi-step business transaction and provides compensation (rollback) hooks
// when a step fails.
//
// Usage:
//
//	sm := saga.NewManager(redisClient)
//	id, err := sm.Start(ctx, "payment_fulfillment", saga.Data{"payment_id": "..."})
//	err = sm.Advance(ctx, id, "billing_activated")
//	err = sm.Complete(ctx, id)
//
// Saga state is stored in Redis with a 72-hour TTL.
package saga

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	// DefaultSagaTTL is how long a saga state persists in Redis.
	DefaultSagaTTL = 72 * time.Hour
)

// State represents the lifecycle state of a saga.
type State string

const (
	StateStarted    State = "STARTED"
	StateInProgress State = "IN_PROGRESS"
	StateCompleted  State = "COMPLETED"
	StateFailed     State = "FAILED"
)

// Data is a free-form map stored alongside the saga for context.
type Data map[string]string

// Instance represents a single saga execution instance.
type Instance struct {
	ID             string   `json:"id"`
	SagaType       string   `json:"saga_type"`
	State          State    `json:"state"`
	StepsCompleted []string `json:"steps_completed"`
	Data           Data     `json:"data"`
	CreatedAt      string   `json:"created_at"`
	UpdatedAt      string   `json:"updated_at"`
	FailedReason   string   `json:"failed_reason,omitempty"`
}

// Manager manages saga state in Redis.
type Manager struct {
	rdb redis.Cmdable
	ttl time.Duration
}

// NewManager creates a new saga Manager using the provided Redis client.
func NewManager(rdb redis.Cmdable) *Manager {
	return &Manager{rdb: rdb, ttl: DefaultSagaTTL}
}

// WithTTL overrides the default TTL for saga state entries.
func (m *Manager) WithTTL(ttl time.Duration) *Manager {
	m.ttl = ttl
	return m
}

func redisKey(sagaType, id string) string {
	return fmt.Sprintf("saga:%s:%s", sagaType, id)
}

// Start creates a new saga instance and saves it to Redis.
// Returns the saga ID.
func (m *Manager) Start(ctx context.Context, sagaType string, data Data) (string, error) {
	id := uuid.New().String()
	now := time.Now().UTC().Format(time.RFC3339)

	inst := Instance{
		ID:             id,
		SagaType:       sagaType,
		State:          StateStarted,
		StepsCompleted: []string{},
		Data:           data,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	b, err := json.Marshal(inst)
	if err != nil {
		return "", fmt.Errorf("saga.Start: marshal: %w", err)
	}

	key := redisKey(sagaType, id)
	if err := m.rdb.Set(ctx, key, b, m.ttl).Err(); err != nil {
		return "", fmt.Errorf("saga.Start: redis set: %w", err)
	}

	return id, nil
}

// Get retrieves a saga instance by type and ID.
func (m *Manager) Get(ctx context.Context, sagaType, id string) (*Instance, error) {
	key := redisKey(sagaType, id)
	val, err := m.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("saga.Get: not found: %s/%s", sagaType, id)
		}
		return nil, fmt.Errorf("saga.Get: redis get: %w", err)
	}

	var inst Instance
	if err := json.Unmarshal([]byte(val), &inst); err != nil {
		return nil, fmt.Errorf("saga.Get: unmarshal: %w", err)
	}
	return &inst, nil
}

// Advance marks a step as completed and moves the saga to IN_PROGRESS.
func (m *Manager) Advance(ctx context.Context, sagaType, id, stepName string) error {
	inst, err := m.Get(ctx, sagaType, id)
	if err != nil {
		return err
	}
	if inst.State == StateCompleted || inst.State == StateFailed {
		return fmt.Errorf("saga.Advance: saga %s is already in terminal state %s", id, inst.State)
	}

	inst.State = StateInProgress
	inst.StepsCompleted = append(inst.StepsCompleted, stepName)
	inst.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	return m.save(ctx, inst)
}

// Complete marks the saga as successfully completed.
func (m *Manager) Complete(ctx context.Context, sagaType, id string) error {
	inst, err := m.Get(ctx, sagaType, id)
	if err != nil {
		return err
	}

	inst.State = StateCompleted
	inst.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	return m.save(ctx, inst)
}

// Fail marks the saga as failed with an optional reason.
func (m *Manager) Fail(ctx context.Context, sagaType, id, reason string) error {
	inst, err := m.Get(ctx, sagaType, id)
	if err != nil {
		// If the instance doesn't exist, we can't fail it gracefully.
		// Log and return.
		return fmt.Errorf("saga.Fail: could not retrieve saga to mark failed: %w", err)
	}

	inst.State = StateFailed
	inst.FailedReason = reason
	inst.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	return m.save(ctx, inst)
}

// HasStep returns true if a step has already been completed in this saga.
// Useful for idempotency checks within a saga.
func (m *Manager) HasStep(ctx context.Context, sagaType, id, stepName string) (bool, error) {
	inst, err := m.Get(ctx, sagaType, id)
	if err != nil {
		return false, err
	}
	for _, s := range inst.StepsCompleted {
		if s == stepName {
			return true, nil
		}
	}
	return false, nil
}

func (m *Manager) save(ctx context.Context, inst *Instance) error {
	b, err := json.Marshal(inst)
	if err != nil {
		return fmt.Errorf("saga.save: marshal: %w", err)
	}
	key := redisKey(inst.SagaType, inst.ID)
	return m.rdb.Set(ctx, key, b, m.ttl).Err()
}
