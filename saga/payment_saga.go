// Package saga — Payment Fulfillment Saga constants and helpers.
//
// The Payment Fulfillment Saga spans 3 services (in Fase 0: 3 modules):
//
//	Step 1 (billing):  ActivateSubscription  → publishes BillingSubscriptionActivated
//	Step 2 (cbt):      RefreshQuotaCache     → invalidates feature quota in Redis
//	Step 3 (future):   NotifySchool          → sends notification via Notification service
//
// The saga is started when a PaymentSucceededEvent is consumed by the
// billing consumer handler.
package saga

const (
	// PaymentFulfillmentSagaType is the saga type key stored in Redis.
	PaymentFulfillmentSagaType = "payment_fulfillment"

	// Step names — used in Advance() and HasStep() calls.
	StepBillingActivated = "billing_activated"
	StepCBTQuotaRefreshed = "cbt_quota_refreshed"
	StepNotificationSent = "notification_sent" // future

	// Data keys stored in the saga instance.
	DataKeyPaymentID      = "payment_id"
	DataKeyInvoiceID      = "invoice_id"
	DataKeySubscriptionID = "subscription_id"
)
