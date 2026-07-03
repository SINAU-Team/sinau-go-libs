package audit

import (
	"context"
	"encoding/json"

	"github.com/SINAU-Team/sinau/libs/event/contracts"
	"github.com/SINAU-Team/sinau/libs/outbox"
	"github.com/SINAU-Team/sinau/libs/security"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type actorKey struct{}

// Actor identifies who performed an auditable action.
type Actor struct {
	UserID   uuid.UUID
	UserName string
}

// RecordParams describes an audit.activity.recorded event.
type RecordParams struct {
	CorrelationID string
	SchoolID      *uuid.UUID
	Actor         Actor
	Action        string
	EntityType    string
	EntityID      string
}

// WithActor stores the actor on a standard context (e.g. from auth middleware).
func WithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, actor)
}

// ActorFromContext resolves the actor from context values or gin claims.
func ActorFromContext(ctx context.Context) Actor {
	if a, ok := ctx.Value(actorKey{}).(Actor); ok && (a.UserID != uuid.Nil || a.UserName != "") {
		return a
	}
	type kvGetter interface {
		Get(string) (interface{}, bool)
	}
	if g, ok := ctx.(kvGetter); ok {
		if v, exists := g.Get("claims"); exists {
			if cl, ok := v.(security.Claims); ok {
				uid, _ := uuid.Parse(cl.UserID)
				name := cl.UserSchoolRole
				if name == "" {
					name = "User"
				}
				return Actor{UserID: uid, UserName: name}
			}
		}
	}
	return Actor{UserName: "System"}
}

// Enqueue publishes audit.activity.recorded outside a DB transaction.
func Enqueue(ctx context.Context, store *outbox.Store, topic string, p RecordParams) error {
	if store == nil || topic == "" {
		return nil
	}
	return enqueue(ctx, store, topic, p)
}

// EnqueueWithTx publishes audit.activity.recorded within a DB transaction.
func EnqueueWithTx(ctx context.Context, store *outbox.Store, tx *gorm.DB, topic string, p RecordParams) error {
	if store == nil || topic == "" {
		return nil
	}
	return enqueue(ctx, store.WithTx(tx), topic, p)
}

func enqueue(ctx context.Context, store *outbox.Store, topic string, p RecordParams) error {
	correlationID := p.CorrelationID
	if correlationID == "" {
		if ctxVal := ctx.Value("correlation_id"); ctxVal != nil {
			if s, ok := ctxVal.(string); ok {
				correlationID = s
			}
		}
	}

	event := contracts.NewBaseEvent(contracts.EventTypeAuditActivityRecorded, correlationID, p.SchoolID)
	recorded := contracts.AuditActivityRecordedEvent{
		BaseEvent:  event,
		UserID:     p.Actor.UserID,
		UserName:   p.Actor.UserName,
		Action:     p.Action,
		EntityType: p.EntityType,
		EntityID:   p.EntityID,
	}
	payload, err := json.Marshal(recorded)
	if err != nil {
		return err
	}

	var aggregateID *uuid.UUID
	if p.Actor.UserID != uuid.Nil {
		aggregateID = &p.Actor.UserID
	}
	_, err = store.EnqueueEvent(ctx, topic, recorded, payload, "audit", aggregateID)
	return err
}
