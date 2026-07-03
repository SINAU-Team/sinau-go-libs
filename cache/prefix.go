package cache

import "time"

// Cache key prefixes for different entities
const (
	InformationSchool = "cache::information_school::"
	Class             = "cache::class::"
	Subjects          = "cache::subjects::"
	Teachers          = "cache::teachers::"
	Students          = "cache::students::"
	TypeExam          = "cache::type_exam::"
	BankQuestion      = "cache::bank_question::"
	Exam              = "cache::exam::"
	ExamSession       = "cache::exam_session::"
	ExamSessionReport = "cache::exam_session_report::"
	ConfigSchool      = "cache::config_school::"
)

// TtlDuration30Second TTL durations
var TtlDuration30Second = time.Duration(30 * time.Second)
var TtlOneDay = time.Duration(24 * time.Hour)

func TtlDuration(duration int64) time.Duration {
	return time.Duration(duration)
}
