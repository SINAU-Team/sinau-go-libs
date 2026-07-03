package contracts

import "github.com/google/uuid"

// ─── Academic Events ───────────────────────────────────────────────────────────

// AcademicStudentEnrolledEvent dipublish saat siswa ditambahkan ke sebuah kelas.
// Consumer (future): Notification service, CBT service (untuk update eligible students).
type AcademicStudentEnrolledEvent struct {
	BaseEvent
	StudentID  uuid.UUID `json:"student_id"`
	NIS        string    `json:"nis"`
	FullName   string    `json:"full_name"`
	ClassID    uuid.UUID `json:"class_id"`
	ClassName  string    `json:"class_name"`
	EnrolledAt string    `json:"enrolled_at"` // RFC3339
}

// AcademicStudentUnenrolledEvent dipublish saat siswa dikeluarkan dari kelas.
type AcademicStudentUnenrolledEvent struct {
	BaseEvent
	StudentID    uuid.UUID `json:"student_id"`
	ClassID      uuid.UUID `json:"class_id"`
	ClassName    string    `json:"class_name"`
	UnenrolledAt string    `json:"unenrolled_at"` // RFC3339
}

// AcademicClassUpdatedEvent dipublish saat ada perubahan pada kelas
// (nama, grade level, jumlah siswa, dll).
type AcademicClassUpdatedEvent struct {
	BaseEvent
	ClassID         uuid.UUID `json:"class_id"`
	ClassName       string    `json:"class_name"`
	GradeLevelID    uuid.UUID `json:"grade_level_id"`
	GradeLevelName  string    `json:"grade_level_name"`
	AcademicYearID  uuid.UUID `json:"academic_year_id"`
	UpdatedByID     uuid.UUID `json:"updated_by_id"`
}

// AcademicSubjectUpdatedEvent is published when a subject is created or updated.
type AcademicSubjectUpdatedEvent struct {
	BaseEvent
	SubjectID uuid.UUID `json:"subject_id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
}

// AcademicTeacherAssignmentChangedEvent is published when a teacher assignment is added or removed.
type AcademicTeacherAssignmentChangedEvent struct {
	BaseEvent
	AssignmentID uuid.UUID `json:"assignment_id"`
	TeacherID    uuid.UUID `json:"teacher_id"`
	SubjectID    uuid.UUID `json:"subject_id"`
	ClassID      uuid.UUID `json:"class_id"`
	GradeID      uuid.UUID `json:"grade_id"`
	Action       string    `json:"action"` // "added" or "removed"
}

// AcademicAcademicYearUpdatedEvent is published when an academic year is activated or updated.
type AcademicAcademicYearUpdatedEvent struct {
	BaseEvent
	AcademicYearID uuid.UUID `json:"academic_year_id"`
	Name           string    `json:"name"`
	IsActive       bool      `json:"is_active"`
}
