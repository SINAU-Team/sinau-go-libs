package contracts

import "github.com/google/uuid"

// IdentityUserCreatedEvent is published when a new user account is created.
type IdentityUserCreatedEvent struct {
	BaseEvent
	UserID   uuid.UUID `json:"user_id"`
	Username string    `json:"username"`
	FullName string    `json:"full_name"`
}

// IdentityUserUpdatedEvent is published when user profile/credentials change.
type IdentityUserUpdatedEvent struct {
	BaseEvent
	UserID   uuid.UUID `json:"user_id"`
	FullName string    `json:"full_name"`
	Username string    `json:"username"`
	Status   string    `json:"status"`
}

// IdentityUserWorkspaceJoinedEvent is published when user joins a school workspace.
type IdentityUserWorkspaceJoinedEvent struct {
	BaseEvent
	UserID       uuid.UUID `json:"user_id"`
	UserSchoolID uuid.UUID `json:"user_school_id"`
	SchoolID     uuid.UUID `json:"school_id"`
	RoleName     string    `json:"role_name"`
}

// TenantSchoolCreatedEvent is published when a new school tenant is created.
type TenantSchoolCreatedEvent struct {
	BaseEvent
	SchoolID       uuid.UUID `json:"school_id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	Address        string    `json:"address"`
	EducationLevel string    `json:"education_level"`
	OwnerUserID    uuid.UUID `json:"owner_user_id"`
}

// TenantSchoolUpdatedEvent is published when school profile changes.
type TenantSchoolUpdatedEvent struct {
	BaseEvent
	SchoolID uuid.UUID `json:"school_id"`
	Name     string    `json:"name"`
	Status   string    `json:"status"`
}

// IdentityOnboardingCompletedEvent is published after academic bootstrap during school onboarding.
// Consumer: billing (monolith) creates FREE subscription and feature limits.
type IdentityOnboardingCompletedEvent struct {
	BaseEvent
	UserID   uuid.UUID `json:"user_id"`
	SchoolID uuid.UUID `json:"school_id"`
}

// AcademicSchoolBootstrappedEvent is published after academic year setup on onboarding.
type AcademicSchoolBootstrappedEvent struct {
	BaseEvent
	SchoolID       uuid.UUID `json:"school_id"`
	AcademicYearID uuid.UUID `json:"academic_year_id"`
}

// AcademicStudentCreatedEvent is published when a student academic record is created.
type AcademicStudentCreatedEvent struct {
	BaseEvent
	StudentID uuid.UUID `json:"student_id"`
	UserID    uuid.UUID `json:"user_id"`
	NIS       string    `json:"nis"`
	FullName  string    `json:"full_name"`
}

// AcademicTeacherCreatedEvent is published when a teacher academic record is created.
type AcademicTeacherCreatedEvent struct {
	BaseEvent
	TeacherID uuid.UUID `json:"teacher_id"`
	UserID    uuid.UUID `json:"user_id"`
	NIP       string    `json:"nip"`
	FullName  string    `json:"full_name"`
}

// AcademicStudentDeactivatedEvent is published when a student is removed/deactivated.
type AcademicStudentDeactivatedEvent struct {
	BaseEvent
	StudentID uuid.UUID `json:"student_id"`
	UserID    uuid.UUID `json:"user_id"`
}
