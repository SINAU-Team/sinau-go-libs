// Package saga — core microservice saga types and step constants.
package saga

import (
	"context"
	"time"
)

const (
	SchoolOnboardingSagaType    = "school_onboarding"
	StudentProvisioningSagaType = "student_provisioning"
	TeacherProvisioningSagaType = "teacher_provisioning"

	StepIdentityWorkspaceJoined = "identity_workspace_joined"
	StepTenantSchoolCreated       = "tenant_school_created"
	StepAcademicBootstrapped      = "academic_bootstrapped"
	StepBillingSubscriptionCreated = "billing_subscription_created"

	StepIdentityUserCreated = "identity_user_created"
	StepAcademicRecordCreated = "academic_record_created"
	StepAcademicEnrolled      = "academic_enrolled"

	DataKeyUserID     = "user_id"
	DataKeySchoolID   = "school_id"
	DataKeyStudentID  = "student_id"
	DataKeyTeacherID  = "teacher_id"
	DataKeyClassID    = "class_id"
	DataKeySagaID     = "saga_id"
)

const StateManualReview State = "MANUAL_REVIEW"

// PutData stores a key-value pair in saga instance data.
func (m *Manager) PutData(ctx context.Context, sagaType, id, key, value string) error {
	inst, err := m.Get(ctx, sagaType, id)
	if err != nil {
		return err
	}
	if inst.Data == nil {
		inst.Data = Data{}
	}
	inst.Data[key] = value
	return m.save(ctx, inst)
}

// MarkManualReview marks a saga for operator intervention.
func (m *Manager) MarkManualReview(ctx context.Context, sagaType, id, reason string) error {
	inst, err := m.Get(ctx, sagaType, id)
	if err != nil {
		return err
	}
	inst.State = StateManualReview
	inst.FailedReason = reason
	inst.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	return m.save(ctx, inst)
}
