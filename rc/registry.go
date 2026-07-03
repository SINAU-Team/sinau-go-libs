package rc

import "net/http"

const (
	CodeSuccess        = "SUCCESS"
	CodeInternalError  = "INTERNAL_ERROR"
	CodeValidation     = "VALIDATION_ERROR"
	CodeUnauthorized   = "UNAUTHORIZED"
	CodeForbidden      = "FORBIDDEN"
	CodeNotFound       = "NOT_FOUND"
	CodeServiceUnavail = "SERVICE_UNAVAILABLE"
)

// CodeDef maps a business code to a human message and HTTP status.
type CodeDef struct {
	Message    string
	HTTPStatus int
}

var registry = map[string]CodeDef{
	CodeSuccess:       {Message: "Success", HTTPStatus: http.StatusOK},
	CodeInternalError: {Message: "General Error", HTTPStatus: http.StatusInternalServerError},
	CodeServiceUnavail: {Message: "Service unavailable", HTTPStatus: http.StatusServiceUnavailable},

	// Auth & identity
	"UNAUTHORIZED":              {Message: "Unauthorized", HTTPStatus: http.StatusUnauthorized},
	"LOGIN_INVALID_CREDENTIALS":   {Message: "Email atau password salah", HTTPStatus: http.StatusUnauthorized},
	"REGISTER_EMAIL_EXISTS":       {Message: "Email sudah terdaftar", HTTPStatus: http.StatusConflict},
	"REGISTER_HASH_FAILED":        {Message: "Gagal memproses password", HTTPStatus: http.StatusInternalServerError},
	"REGISTER_CREATE_FAILED":      {Message: "Gagal membuat akun", HTTPStatus: http.StatusInternalServerError},
	"USER_NOT_FOUND":              {Message: "User tidak ditemukan", HTTPStatus: http.StatusNotFound},
	"INVALID_USER_ID":             {Message: "User ID tidak valid", HTTPStatus: http.StatusBadRequest},
	"PROVISION_HASH_FAILED":       {Message: "Gagal memproses password", HTTPStatus: http.StatusInternalServerError},
	"PROVISION_USER_FAILED":       {Message: "Gagal membuat user", HTTPStatus: http.StatusInternalServerError},
	"DEACTIVATE_USER_FAILED":      {Message: "Gagal menonaktifkan user", HTTPStatus: http.StatusInternalServerError},
	"UPDATE_HASH_FAILED":          {Message: "Gagal memperbarui password", HTTPStatus: http.StatusInternalServerError},
	"ONBOARDING_SAGA_START_FAILED": {Message: "Gagal memulai onboarding", HTTPStatus: http.StatusInternalServerError},
	"ONBOARDING_TENANT_FAILED":    {Message: "Gagal membuat sekolah", HTTPStatus: http.StatusInternalServerError},
	"ONBOARDING_IDENTITY_FAILED":  {Message: "Gagal memproses identitas", HTTPStatus: http.StatusInternalServerError},
	"ONBOARDING_ACADEMIC_FAILED":  {Message: "Gagal memproses data akademik", HTTPStatus: http.StatusInternalServerError},
	"ONBOARDING_BILLING_EVENT_FAILED": {Message: "Gagal memproses billing", HTTPStatus: http.StatusInternalServerError},

	// Validation & context
	CodeValidation:            {Message: "Validasi gagal", HTTPStatus: http.StatusBadRequest},
	"ERROR_VALIDATION_FORM":   {Message: "Form tidak valid", HTTPStatus: http.StatusBadRequest},
	"SCHOOL_CONTEXT_REQUIRED": {Message: "Konteks sekolah diperlukan", HTTPStatus: http.StatusBadRequest},
	"STUDENT_CONTEXT_REQUIRED": {Message: "Konteks siswa diperlukan", HTTPStatus: http.StatusBadRequest},
	"TEACHER_CONTEXT_REQUIRED": {Message: "Konteks guru diperlukan", HTTPStatus: http.StatusBadRequest},
	"USER_CONTEXT_REQUIRED":   {Message: "Konteks user diperlukan", HTTPStatus: http.StatusBadRequest},
	"INVALID_ID":              {Message: "ID tidak valid", HTTPStatus: http.StatusBadRequest},
	"INVALID_SCHOOL_ID":       {Message: "School ID tidak valid", HTTPStatus: http.StatusBadRequest},
	"INVALID_CLASS_ID":        {Message: "Class ID tidak valid", HTTPStatus: http.StatusBadRequest},
	"INVALID_EXAM_ID":         {Message: "Exam ID tidak valid", HTTPStatus: http.StatusBadRequest},
	"INVALID_STUDENT_ID":      {Message: "Student ID tidak valid", HTTPStatus: http.StatusBadRequest},
	"INVALID_START_DATE":      {Message: "Tanggal mulai tidak valid", HTTPStatus: http.StatusBadRequest},
	"INVALID_END_DATE":        {Message: "Tanggal selesai tidak valid", HTTPStatus: http.StatusBadRequest},
	"FILE_REQUIRED":           {Message: "File diperlukan", HTTPStatus: http.StatusBadRequest},
	"FAILED_OPEN_FILE":        {Message: "Gagal membuka file", HTTPStatus: http.StatusBadRequest},
	"TYPE_REQUIRED":           {Message: "Tipe diperlukan", HTTPStatus: http.StatusBadRequest},
	"CATEGORY_REQUIRED":       {Message: "Kategori diperlukan", HTTPStatus: http.StatusBadRequest},

	// Authorization
	CodeForbidden:                    {Message: "Akses ditolak", HTTPStatus: http.StatusForbidden},
	"FEATURE_LIMIT_EXCEEDED":           {Message: "Batas fitur tercapai", HTTPStatus: http.StatusForbidden},
	"SCHOOL_ACCESS_DENIED":             {Message: "Akses sekolah ditolak", HTTPStatus: http.StatusForbidden},
	"FORBIDDEN_TEACHER_NOT_AUTHORIZED_FOR_SESSION": {Message: "Guru tidak berwenang untuk sesi ini", HTTPStatus: http.StatusForbidden},
	"TEACHER_NOT_ASSIGNED_TO_SUBJECT_OR_GRADE":   {Message: "Guru tidak ditugaskan ke mata pelajaran/kelas", HTTPStatus: http.StatusForbidden},
	"TEACHER_NOT_ASSIGNED_TO_CLASS":    {Message: "Guru tidak ditugaskan ke kelas", HTTPStatus: http.StatusForbidden},
	"UNAUTHORIZED_ACCESS_INVOICE":      {Message: "Akses invoice ditolak", HTTPStatus: http.StatusForbidden},

	// Not found
	"SCHOOL_NOT_FOUND":         {Message: "Sekolah tidak ditemukan", HTTPStatus: http.StatusNotFound},
	"STUDENT_NOT_FOUND":        {Message: "Siswa tidak ditemukan", HTTPStatus: http.StatusNotFound},
	"TEACHER_NOT_FOUND":        {Message: "Guru tidak ditemukan", HTTPStatus: http.StatusNotFound},
	"EXAM_NOT_FOUND":           {Message: "Ujian tidak ditemukan", HTTPStatus: http.StatusNotFound},
	"EXAM_QUESTION_NOT_FOUND":  {Message: "Soal ujian tidak ditemukan", HTTPStatus: http.StatusNotFound},
	"SUBSCRIPTION_NOT_FOUND":   {Message: "Langganan tidak ditemukan", HTTPStatus: http.StatusNotFound},
	"INVOICE_NOT_FOUND":        {Message: "Invoice tidak ditemukan", HTTPStatus: http.StatusNotFound},
	"PAYMENT_NOT_FOUND":        {Message: "Pembayaran tidak ditemukan", HTTPStatus: http.StatusNotFound},
	"FREE_PLAN_NOT_FOUND":      {Message: "Paket gratis tidak ditemukan", HTTPStatus: http.StatusNotFound},
	"SAGA_NOT_FOUND":           {Message: "Saga tidak ditemukan", HTTPStatus: http.StatusNotFound},

	// Conflict & business rules
	"SLUG_EXISTS":                    {Message: "Slug sudah digunakan", HTTPStatus: http.StatusConflict},
	"INVOICE_ALREADY_PAID":           {Message: "Invoice sudah dibayar", HTTPStatus: http.StatusConflict},
	"EXAM_NOT_IN_DRAFT_STATUS":       {Message: "Ujian bukan status draft", HTTPStatus: http.StatusConflict},
	"MULTIPLE_CHOICE_MIN_2_OPTIONS":  {Message: "Pilihan ganda minimal 2 opsi", HTTPStatus: http.StatusBadRequest},
	"MULTIPLE_CHOICE_REQUIRED_CORRECT_OPTION": {Message: "Pilihan ganda memerlukan jawaban benar", HTTPStatus: http.StatusBadRequest},
	"QUESTION_CONTENT_REQUIRED":      {Message: "Konten soal diperlukan", HTTPStatus: http.StatusBadRequest},
	"QUESTION_BANK_ID_REQUIRED_FOR_SAVE": {Message: "Question bank ID diperlukan", HTTPStatus: http.StatusBadRequest},

	// Tenant
	"SLUG_CHECK_FAILED":    {Message: "Gagal memeriksa slug", HTTPStatus: http.StatusInternalServerError},
	"CREATE_SCHOOL_FAILED": {Message: "Gagal membuat sekolah", HTTPStatus: http.StatusInternalServerError},
	"UPDATE_SCHOOL_FAILED": {Message: "Gagal memperbarui sekolah", HTTPStatus: http.StatusInternalServerError},
	"GET_SETTINGS_FAILED":  {Message: "Gagal mengambil pengaturan", HTTPStatus: http.StatusInternalServerError},
	"UPDATE_SETTINGS_FAILED": {Message: "Gagal memperbarui pengaturan", HTTPStatus: http.StatusInternalServerError},

	// Academic
	"BOOTSTRAP_FAILED":         {Message: "Gagal bootstrap sekolah", HTTPStatus: http.StatusInternalServerError},
	"STUDENT_IDENTITY_FAILED":  {Message: "Gagal memproses identitas siswa", HTTPStatus: http.StatusInternalServerError},
	"STUDENT_CREATE_FAILED":    {Message: "Gagal membuat siswa", HTTPStatus: http.StatusInternalServerError},

	// Billing
	"FAILED_CREATE_PLAN":              {Message: "Gagal membuat paket", HTTPStatus: http.StatusInternalServerError},
	"FAILED_LIST_PLAN":                {Message: "Gagal mengambil daftar paket", HTTPStatus: http.StatusInternalServerError},
	"FAILED_CREATE_FEATURE":           {Message: "Gagal membuat fitur", HTTPStatus: http.StatusInternalServerError},
	"FAILED_LIST_FEATURE":             {Message: "Gagal mengambil daftar fitur", HTTPStatus: http.StatusInternalServerError},
	"FAILED_SUBSCRIBE_PLAN":           {Message: "Gagal berlangganan paket", HTTPStatus: http.StatusInternalServerError},
	"FAILED_CREATE_FEATURE_LIMIT":     {Message: "Gagal membuat batas fitur", HTTPStatus: http.StatusInternalServerError},
	"FAILED_SET_SCHOOL_FEATURE_LIMIT": {Message: "Gagal mengatur batas fitur sekolah", HTTPStatus: http.StatusInternalServerError},
	"FAILED_GET_SUBSCRIPTION":         {Message: "Gagal mengambil langganan", HTTPStatus: http.StatusInternalServerError},
	"FAILED_LIST_FEATURE_BY_PLAN":     {Message: "Gagal mengambil fitur paket", HTTPStatus: http.StatusInternalServerError},
	"FAILED_LIST_SCHOOL_LIMITS":       {Message: "Gagal mengambil batas sekolah", HTTPStatus: http.StatusInternalServerError},
	"FAILED_LIST_INVOICES":            {Message: "Gagal mengambil daftar invoice", HTTPStatus: http.StatusInternalServerError},
	"FAILED_UPDATE_SUBSCRIPTION":      {Message: "Gagal memperbarui langganan", HTTPStatus: http.StatusInternalServerError},
	"FAILED_FIND_FREE_PLAN":           {Message: "Gagal mencari paket gratis", HTTPStatus: http.StatusInternalServerError},
	"FAILED_CREATE_FREE_SUBSCRIPTION": {Message: "Gagal membuat langganan gratis", HTTPStatus: http.StatusInternalServerError},
	"FAILED_CLEAR_SCHOOL_LIMITS":      {Message: "Gagal menghapus batas sekolah", HTTPStatus: http.StatusInternalServerError},
	"FAILED_MARSHAL_FEATURE_LIMIT_EVENT": {Message: "Gagal memproses event batas fitur", HTTPStatus: http.StatusInternalServerError},
	"FAILED_MARSHAL_SUBSCRIPTION_EVENT":  {Message: "Gagal memproses event langganan", HTTPStatus: http.StatusInternalServerError},
	"INVOICE_REPO_NOT_INITIALIZED":    {Message: "Invoice repository belum diinisialisasi", HTTPStatus: http.StatusInternalServerError},
	"FAILED_GET_INVOICE":              {Message: "Gagal mengambil invoice", HTTPStatus: http.StatusInternalServerError},
	"FAILED_GENERATE_PDF":             {Message: "Gagal menghasilkan PDF", HTTPStatus: http.StatusInternalServerError},

	// Payment
	"INVALID_SIGNATURE":                  {Message: "Signature tidak valid", HTTPStatus: http.StatusBadRequest},
	"INVALID_PAYLOAD":                    {Message: "Payload tidak valid", HTTPStatus: http.StatusBadRequest},
	"FAILED_CREATE_TRIPAY_TRANSACTION":   {Message: "Gagal membuat transaksi Tripay", HTTPStatus: http.StatusInternalServerError},
	"FAILED_GET_PAYMENTS":                {Message: "Gagal mengambil pembayaran", HTTPStatus: http.StatusInternalServerError},

	// Media
	"UPLOAD_FAILED": {Message: "Gagal mengunggah file", HTTPStatus: http.StatusInternalServerError},

	// CBT / Saga
	"SAGA_DATA_INVALID":        {Message: "Data saga tidak valid", HTTPStatus: http.StatusBadRequest},
	"SAGA_RETRY_NOT_SUPPORTED": {Message: "Retry saga tidak didukung", HTTPStatus: http.StatusBadRequest},
	"SAGA_STEP_NOT_SUPPORTED":  {Message: "Langkah saga tidak didukung", HTTPStatus: http.StatusBadRequest},
	"FAILED_TO_MARSHAL_KAFKA_MESSAGE": {Message: "Gagal memproses pesan Kafka", HTTPStatus: http.StatusInternalServerError},
}

// Lookup returns the definition for a business code, with fallback for unknown codes.
func Lookup(code string) CodeDef {
	if def, ok := registry[code]; ok {
		return def
	}
	return CodeDef{Message: code, HTTPStatus: http.StatusInternalServerError}
}
