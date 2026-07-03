package saga

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// setupMiniRedis starts an in-memory Redis server and returns a client
// connected to it. Call defer mr.Close() in the calling test.
func setupMiniRedis(t *testing.T) (*miniredis.Miniredis, *redis.Client) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return mr, client
}

func TestSagaStartAndGet(t *testing.T) {
	mr, rdb := setupMiniRedis(t)
	defer mr.Close()

	sm := NewManager(rdb)
	ctx := context.Background()

	id, err := sm.Start(ctx, "test_saga", Data{"key": "value"})
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if id == "" {
		t.Fatal("expected non-empty saga ID")
	}

	inst, err := sm.Get(ctx, "test_saga", id)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if inst.State != StateStarted {
		t.Errorf("expected state STARTED, got %s", inst.State)
	}
	if inst.Data["key"] != "value" {
		t.Errorf("expected data key=value, got %s", inst.Data["key"])
	}
}

func TestSagaAdvance(t *testing.T) {
	mr, rdb := setupMiniRedis(t)
	defer mr.Close()

	sm := NewManager(rdb)
	ctx := context.Background()

	id, _ := sm.Start(ctx, PaymentFulfillmentSagaType, Data{
		DataKeyPaymentID: "pay-123",
	})

	if err := sm.Advance(ctx, PaymentFulfillmentSagaType, id, StepBillingActivated); err != nil {
		t.Fatalf("Advance failed: %v", err)
	}

	inst, _ := sm.Get(ctx, PaymentFulfillmentSagaType, id)
	if inst.State != StateInProgress {
		t.Errorf("expected IN_PROGRESS, got %s", inst.State)
	}
	if len(inst.StepsCompleted) != 1 || inst.StepsCompleted[0] != StepBillingActivated {
		t.Errorf("expected steps [billing_activated], got %v", inst.StepsCompleted)
	}
}

func TestSagaHasStep(t *testing.T) {
	mr, rdb := setupMiniRedis(t)
	defer mr.Close()

	sm := NewManager(rdb)
	ctx := context.Background()

	id, _ := sm.Start(ctx, PaymentFulfillmentSagaType, Data{})
	_ = sm.Advance(ctx, PaymentFulfillmentSagaType, id, StepBillingActivated)

	has, err := sm.HasStep(ctx, PaymentFulfillmentSagaType, id, StepBillingActivated)
	if err != nil || !has {
		t.Errorf("expected HasStep=true for %s, got err=%v has=%v", StepBillingActivated, err, has)
	}

	has, err = sm.HasStep(ctx, PaymentFulfillmentSagaType, id, StepCBTQuotaRefreshed)
	if err != nil || has {
		t.Errorf("expected HasStep=false for %s, got err=%v has=%v", StepCBTQuotaRefreshed, err, has)
	}
}

func TestSagaComplete(t *testing.T) {
	mr, rdb := setupMiniRedis(t)
	defer mr.Close()

	sm := NewManager(rdb)
	ctx := context.Background()

	id, _ := sm.Start(ctx, PaymentFulfillmentSagaType, Data{})
	_ = sm.Advance(ctx, PaymentFulfillmentSagaType, id, StepBillingActivated)
	_ = sm.Advance(ctx, PaymentFulfillmentSagaType, id, StepCBTQuotaRefreshed)

	if err := sm.Complete(ctx, PaymentFulfillmentSagaType, id); err != nil {
		t.Fatalf("Complete failed: %v", err)
	}

	inst, _ := sm.Get(ctx, PaymentFulfillmentSagaType, id)
	if inst.State != StateCompleted {
		t.Errorf("expected COMPLETED, got %s", inst.State)
	}
}

func TestSagaFail(t *testing.T) {
	mr, rdb := setupMiniRedis(t)
	defer mr.Close()

	sm := NewManager(rdb)
	ctx := context.Background()

	id, _ := sm.Start(ctx, PaymentFulfillmentSagaType, Data{})

	if err := sm.Fail(ctx, PaymentFulfillmentSagaType, id, "database error"); err != nil {
		t.Fatalf("Fail failed: %v", err)
	}

	inst, _ := sm.Get(ctx, PaymentFulfillmentSagaType, id)
	if inst.State != StateFailed {
		t.Errorf("expected FAILED, got %s", inst.State)
	}
	if inst.FailedReason != "database error" {
		t.Errorf("expected reason 'database error', got %s", inst.FailedReason)
	}
}

func TestSagaAdvanceOnTerminalState(t *testing.T) {
	mr, rdb := setupMiniRedis(t)
	defer mr.Close()

	sm := NewManager(rdb)
	ctx := context.Background()

	id, _ := sm.Start(ctx, PaymentFulfillmentSagaType, Data{})
	_ = sm.Complete(ctx, PaymentFulfillmentSagaType, id)

	err := sm.Advance(ctx, PaymentFulfillmentSagaType, id, StepBillingActivated)
	if err == nil {
		t.Error("expected error when advancing completed saga, got nil")
	}
}

func TestSagaGetNotFound(t *testing.T) {
	mr, rdb := setupMiniRedis(t)
	defer mr.Close()

	sm := NewManager(rdb)
	ctx := context.Background()

	_, err := sm.Get(ctx, "test_saga", "nonexistent-id")
	if err == nil {
		t.Error("expected error for nonexistent saga, got nil")
	}
}
