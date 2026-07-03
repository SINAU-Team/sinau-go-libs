// Package contracts mendefinisikan kontrak event (schema) untuk semua event
// yang dipublish ke Kafka dalam sistem SINAU Platform.
//
// Setiap event contract bersifat immutable setelah deploy ke production.
// Perubahan breaking harus menggunakan versi baru (v2, v3, dst).
//
// JSON field names menggunakan snake_case untuk kompatibilitas dengan semua consumer.
package contracts

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// EventVersion mendefinisikan versi schema event.
type EventVersion string

const (
	EventVersionV1 EventVersion = "v1"
)

// BaseEvent adalah header yang WAJIB ada di setiap event yang dipublish ke Kafka.
// Semua event struct harus embed BaseEvent.
type BaseEvent struct {
	// EventID adalah UUID unik untuk setiap event. Digunakan untuk idempotency.
	EventID string `json:"event_id"`

	// EventType adalah nama event dalam format "domain.entity.action".
	// Contoh: "cbt.attempt.submitted", "academic.student.enrolled"
	EventType string `json:"event_type"`

	// EventVersion adalah versi schema event. Increment saat ada breaking change.
	EventVersion EventVersion `json:"event_version"`

	// OccurredAt adalah waktu event terjadi (bukan waktu publish ke Kafka).
	OccurredAt time.Time `json:"occurred_at"`

	// CorrelationID adalah ID yang menghubungkan event dengan HTTP request asalnya.
	// Diambil dari X-Correlation-ID header request.
	CorrelationID string `json:"correlation_id"`

	// CausationID adalah event_id atau command_id yang menyebabkan event ini terjadi.
	// Kosong untuk event pertama dalam sebuah chain.
	CausationID string `json:"causation_id,omitempty"`

	// SagaID adalah ID saga jika event ini bagian dari distributed transaction.
	SagaID string `json:"saga_id,omitempty"`

	// SchoolID adalah ID sekolah yang terkait dengan event.
	// Null untuk event yang tidak terkait dengan sekolah tertentu.
	SchoolID *uuid.UUID `json:"school_id,omitempty"`
}

func EnsureEventType(actual, expected string) error {
	if actual == expected {
		return nil
	}
	return fmt.Errorf("unexpected event_type %q, expected %q", actual, expected)
}

type BaseEventOption func(*BaseEvent)

func WithCausationID(causationID string) BaseEventOption {
	return func(e *BaseEvent) {
		e.CausationID = causationID
	}
}

func WithSagaID(sagaID string) BaseEventOption {
	return func(e *BaseEvent) {
		e.SagaID = sagaID
	}
}

// NewBaseEvent membuat BaseEvent baru dengan EventID yang unik.
func NewBaseEvent(eventType string, correlationID string, schoolID *uuid.UUID) BaseEvent {
	return NewBaseEventWithOptions(eventType, correlationID, schoolID)
}

func NewBaseEventWithOptions(eventType string, correlationID string, schoolID *uuid.UUID, opts ...BaseEventOption) BaseEvent {
	event := BaseEvent{
		EventID:       uuid.New().String(),
		EventType:     eventType,
		EventVersion:  EventVersionV1,
		OccurredAt:    time.Now().UTC(),
		CorrelationID: correlationID,
		SchoolID:      schoolID,
	}
	for _, opt := range opts {
		opt(&event)
	}
	return event
}

// ─── Event Type Constants ──────────────────────────────────────────────────────

const (
	// CBT Events
	EventTypeCBTExamPublished    = "cbt.exam.published"
	EventTypeCBTSessionActivated = "cbt.session.activated"
	EventTypeCBTSessionEnded     = "cbt.session.ended"
	EventTypeCBTAttemptStarted   = "cbt.attempt.started"
	EventTypeCBTAttemptSubmitted = "cbt.attempt.submitted"
	EventTypeCBTAttemptGraded    = "cbt.attempt.graded"

	// Academic Events
	EventTypeAcademicStudentEnrolled   = "academic.student.enrolled"
	EventTypeAcademicStudentUnenrolled = "academic.student.unenrolled"
	EventTypeAcademicClassUpdated      = "academic.class.updated"
	EventTypeAcademicSubjectUpdated            = "academic.subject.updated"
	EventTypeAcademicTeacherAssignmentChanged  = "academic.teacher_assignment.changed"
	EventTypeAcademicAcademicYearUpdated       = "academic.academic_year.updated"
	EventTypeAcademicStudentCreated            = "academic.student.created"
	EventTypeAcademicStudentDeactivated = "academic.student.deactivated"
	EventTypeAcademicTeacherCreated    = "academic.teacher.created"
	EventTypeAcademicSchoolBootstrapped = "academic.school.bootstrapped"

	// Identity Events
	EventTypeIdentityUserCreated          = "identity.user.created"
	EventTypeIdentityUserUpdated          = "identity.user.updated"
	EventTypeIdentityUserWorkspaceJoined  = "identity.user_workspace.joined"
	EventTypeIdentityOnboardingCompleted  = "identity.onboarding.completed"

	// Tenant Events
	EventTypeTenantSchoolCreated = "tenant.school.created"
	EventTypeTenantSchoolUpdated = "tenant.school.updated"

	// Billing Events
	EventTypeBillingSubscriptionActivated = "billing.subscription.activated"
	EventTypeBillingFeatureLimitChanged   = "billing.feature_limit.changed"

	// Payment Events
	EventTypePaymentSucceeded = "payment.payment.succeeded"

	// Audit Events
	EventTypeAuditActivityRecorded = "audit.activity.recorded"
)
