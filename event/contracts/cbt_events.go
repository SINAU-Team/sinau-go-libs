package contracts

import "github.com/google/uuid"

// ─── CBT Events ────────────────────────────────────────────────────────────────

// CBTExamPublishedEvent dipublish saat exam diubah statusnya menjadi "published".
// Consumer: tidak ada di Fase 0, siap untuk CBT Analytics service di Fase 2+.
type CBTExamPublishedEvent struct {
	BaseEvent
	ExamID          uuid.UUID  `json:"exam_id"`
	ExamName        string     `json:"exam_name"`
	SubjectID       uuid.UUID  `json:"subject_id"`
	SubjectName     string     `json:"subject_name"`
	GradeID         uuid.UUID  `json:"grade_id"`
	GradeName       string     `json:"grade_name"`
	DurationMinutes int        `json:"duration_minutes"`
	TotalQuestions  int        `json:"total_questions"`
	ExamTypeID      uuid.UUID  `json:"exam_type_id"`
	PublishedByID   uuid.UUID  `json:"published_by_id"`
}

// CBTSessionActivatedEvent dipublish saat session diaktifkan (status → "ongoing").
// Consumer: tidak ada di Fase 0.
type CBTSessionActivatedEvent struct {
	BaseEvent
	SessionID    uuid.UUID   `json:"session_id"`
	ExamID       uuid.UUID   `json:"exam_id"`
	ExamName     string      `json:"exam_name"`
	ClassIDs     []uuid.UUID `json:"class_ids"`
	StartedAt    string      `json:"started_at"` // RFC3339
	EndedAt      string      `json:"ended_at"`   // RFC3339
	ActivatedBy  uuid.UUID   `json:"activated_by_id"`
}

// CBTSessionEndedEvent dipublish saat session berakhir (status → "ended").
type CBTSessionEndedEvent struct {
	BaseEvent
	SessionID    uuid.UUID `json:"session_id"`
	ExamID       uuid.UUID `json:"exam_id"`
	TotalAttempts int      `json:"total_attempts"`
	EndedAt      string   `json:"ended_at"` // RFC3339
}

// CBTAttemptStartedEvent dipublish saat siswa mulai mengerjakan ujian.
// Consumer: tidak ada di Fase 0, berguna untuk real-time monitoring.
type CBTAttemptStartedEvent struct {
	BaseEvent
	AttemptID uuid.UUID `json:"attempt_id"`
	SessionID uuid.UUID `json:"session_id"`
	ExamID    uuid.UUID `json:"exam_id"`
	StudentID uuid.UUID `json:"student_id"`
	StartedAt string    `json:"started_at"` // RFC3339
}

// CBTAttemptSubmittedEvent dipublish saat siswa menyerahkan ujian.
// Consumer (existing): cbt module consumer untuk trigger grading.
// Consumer (future): Analytics, notification service.
type CBTAttemptSubmittedEvent struct {
	BaseEvent
	AttemptID   uuid.UUID `json:"attempt_id"`
	SessionID   uuid.UUID `json:"session_id"`
	ExamID      uuid.UUID `json:"exam_id"`
	StudentID   uuid.UUID `json:"student_id"`
	SubmittedAt string    `json:"submitted_at"` // RFC3339
}

// CBTAttemptGradedEvent dipublish setelah grading selesai dilakukan consumer.
// Consumer (future): Notification service, analytics.
type CBTAttemptGradedEvent struct {
	BaseEvent
	AttemptID   uuid.UUID `json:"attempt_id"`
	SessionID   uuid.UUID `json:"session_id"`
	ExamID      uuid.UUID `json:"exam_id"`
	StudentID   uuid.UUID `json:"student_id"`
	TotalScore  float64   `json:"total_score"`
	MaxScore    float64   `json:"max_score"`
	IsPassed    bool      `json:"is_passed"`
	GradedAt    string    `json:"graded_at"` // RFC3339
}
