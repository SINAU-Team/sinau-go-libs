package config

import "sync"

var (
	once   sync.Once
	config *Config
)

// Config holds all application configuration
type Config struct {
	App       AppConfig       `mapstructure:"app"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Redis     RedisConfig     `mapstructure:"redis"`
	Security  SecurityConfig  `mapstructure:"security"`
	Minio     MinioConfig     `mapstructure:"minio"`
	Docx      DocxConfig      `mapstructure:"docx"`
	Kafka     KafkaConfig     `mapstructure:"kafka"`
	Tripay    TripayConfig    `mapstructure:"tripay"`
	Faspay    FaspayConfig    `mapstructure:"faspay"`
	Telemetry TelemetryConfig `mapstructure:"telemetry"`
	Services  ServicesConfig  `mapstructure:"services"`
}

// TelemetryConfig holds OTel tracing settings
type TelemetryConfig struct {
	OTLPEndpoint string `mapstructure:"otlpEndpoint"` // e.g. localhost:4317
	Enabled      bool   `mapstructure:"enabled"`
}

// TripayConfig holds Tripay configuration
type TripayConfig struct {
	MerchantCode string `mapstructure:"merchantCode"`
	APIKey       string `mapstructure:"apiKey"`
	PrivateKey   string `mapstructure:"privateKey"`
	BaseURL      string `mapstructure:"baseUrl"`
}

// FaspayConfig holds Faspay SNAP configuration
type FaspayConfig struct {
	MerchantName   string `mapstructure:"merchantName"`
	PartnerID      string `mapstructure:"partnerId"`
	ChannelID      string `mapstructure:"channelId"`
	MerchantID     string `mapstructure:"merchantId"`
	BaseURL        string `mapstructure:"baseUrl"`
	PrivateKey     string `mapstructure:"privateKey"`
	PrivateKeyPath string `mapstructure:"privateKeyPath"`
	PublicKey      string `mapstructure:"publicKey"`
	PublicKeyPath  string `mapstructure:"publicKeyPath"`
	Origin         string `mapstructure:"origin"`
}

// AppConfig holds application configuration
type AppConfig struct {
	Env                string   `mapstructure:"env"`
	Port               string   `mapstructure:"port"`
	Name               string   `mapstructure:"name"`
	ContextPath        string   `mapstructure:"contextPath"`
	Timezone           string   `mapstructure:"timezone"`
	Audience           string   `mapstructure:"audience"`
	CorsAllowedOrigins []string `mapstructure:"corsAllowedOrigins"`
	CorsAllowedMethods []string `mapstructure:"corsAllowedMethods"`
	CorsAllowedHeaders []string `mapstructure:"corsAllowedHeaders"`
}

type DocxConfig struct {
	EngineURL string `mapstructure:"engineUrl"`
}

// KafkaConfig holds Kafka configuration
type KafkaConfig struct {
	BrokerURLs    []string    `mapstructure:"brokerUrls"`
	ExamConfig    ExamConfig  `mapstructure:"examConfig"`
	EventTopics   EventTopics `mapstructure:"eventTopics"`
	Username      string      `mapstructure:"username"`
	Password      string      `mapstructure:"password"`
	SecurityProto string      `mapstructure:"securityProto"`
	ClientID      string      `mapstructure:"clientId"`
}

// ExamConfig holds exam configuration
type ExamConfig struct {
	AttemptTopic string `mapstructure:"attemptTopic"`
	GroupID      string `mapstructure:"groupId"`
}

// EventTopics holds topic names for new event contracts
type EventTopics struct {
	IdentityUserTopic       string `mapstructure:"identityUserTopic"`
	IdentityOnboardingTopic string `mapstructure:"identityOnboardingTopic"`
	TenantSchoolTopic       string `mapstructure:"tenantSchoolTopic"`
	AcademicStudentTopic    string `mapstructure:"academicStudentTopic"`
	AcademicClassTopic      string `mapstructure:"academicClassTopic"`
	AcademicTeacherTopic    string `mapstructure:"academicTeacherTopic"`
	CbtExamTopic            string `mapstructure:"cbtExamTopic"`
	CbtSessionTopic         string `mapstructure:"cbtSessionTopic"`
	CbtAttemptTopic         string `mapstructure:"cbtAttemptTopic"`
	AuditActivityTopic      string `mapstructure:"auditActivityTopic"`
	BillingTopic            string `mapstructure:"billingTopic"`
	PaymentTopic            string `mapstructure:"paymentTopic"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Type          string     `mapstructure:"type"`
	Host          string     `mapstructure:"host"`
	Port          string     `mapstructure:"port"`
	Name          string     `mapstructure:"name"`
	User          string     `mapstructure:"user"`
	Password      string     `mapstructure:"password"`
	Pool          PoolConfig `mapstructure:"pool"`
	SlowThreshold int        `mapstructure:"slowThreshold"` // in milliseconds
	LogLevel      string     `mapstructure:"logLevel"`      // silent, error, warn, info
}

// PoolConfig holds database connection pool settings
type PoolConfig struct {
	MaxOpen     int `mapstructure:"maxOpen"`     // Max open connections
	MaxIdle     int `mapstructure:"maxIdle"`     // Max idle connections
	MaxLifetime int `mapstructure:"maxLifetime"` // Max lifetime in seconds
	MaxIdleTime int `mapstructure:"maxIdleTime"` // Max idle time in seconds
}

// RedisConfig holds Redis configuration
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// SecurityConfig holds security configuration
type SecurityConfig struct {
	SecretKey          string `mapstructure:"secretKey"`
	PublicClientID     string `mapstructure:"publicClientId"`
	PublicClientSecret string `mapstructure:"publicClientSecret"`
	PublicSkewSeconds  int    `mapstructure:"publicSkewSeconds"`
}

// MinioConfig holds MinIO configuration
type MinioConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	Bucket    string `mapstructure:"bucket"`
	AccessKey string `mapstructure:"accessKey"`
	SecretKey string `mapstructure:"secretKey"`
	SSL       bool   `mapstructure:"ssl"`
}
