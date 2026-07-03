package contracts

import "github.com/google/uuid"

// ─── Billing Events ────────────────────────────────────────────────────────────

// BillingSubscriptionActivatedEvent dipublish saat subscription sekolah diaktifkan
// (baik dari onboarding, upgrade plan, atau payment fulfilled).
// Consumer (future): Notification service.
type BillingSubscriptionActivatedEvent struct {
	BaseEvent
	SubscriptionID uuid.UUID `json:"subscription_id"`
	PlanID         uuid.UUID `json:"plan_id"`
	PlanName       string    `json:"plan_name"`
	StartDate      string    `json:"start_date"` // RFC3339
	EndDate        *string   `json:"end_date,omitempty"`
	ActivatedByID  *uuid.UUID `json:"activated_by_id,omitempty"`
}

// BillingFeatureLimitChangedEvent dipublish saat feature limits sekolah berubah
// (mis. setelah upgrade plan atau payment sukses).
// Consumer (future): API Gateway untuk update quota cache.
type BillingFeatureLimitChangedEvent struct {
	BaseEvent
	FeatureKey   string  `json:"feature_key"`
	LimitValue   int     `json:"limit_value"`
	LimitUnit    string  `json:"limit_unit"`
	PreviousLimit *int   `json:"previous_limit,omitempty"`
}

// ─── Payment Events ────────────────────────────────────────────────────────────

// PaymentSucceededEvent dipublish saat payment berhasil dikonfirmasi (dari callback Tripay
// atau dari reconciliation worker).
// Consumer (future): Billing service untuk activate subscription.
type PaymentSucceededEvent struct {
	BaseEvent
	PaymentID         uuid.UUID `json:"payment_id"`
	InvoiceID         uuid.UUID `json:"invoice_id"`
	SubscriptionID    *uuid.UUID `json:"subscription_id,omitempty"`
	ExternalReference string    `json:"external_reference"`
	Amount            float64   `json:"amount"`
	PaymentMethod     string    `json:"payment_method"`
	PaidAt            string    `json:"paid_at"` // RFC3339
}
