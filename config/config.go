package config

import (
	"strings"

	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

// Load initializes and returns the application configuration
func Load() *Config {
	once.Do(func() {
		v := viper.New()

		// Config file settings
		v.SetConfigName("config")
		v.SetConfigType("yml")
		v.AddConfigPath(".")
		v.AddConfigPath("./config")
		v.AddConfigPath("/etc/academic-service/")

		// Set defaults
		setDefaults(v)

		// Enable environment variable override
		v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
		v.AutomaticEnv()

		// Read config file
		if err := v.ReadInConfig(); err != nil {
			log.Warn().Err(err).Msg("Config file not found, using defaults and environment variables")
		} else {
			log.Info().Str("file", v.ConfigFileUsed()).Msg("Config loaded")
		}

		// Unmarshal config
		config = &Config{}
		if err := v.Unmarshal(config); err != nil {
			log.Fatal().Err(err).Msg("Failed to unmarshal config")
		}
	})

	return config
}

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// App defaults
	v.SetDefault("app.env", "development")
	v.SetDefault("app.port", "8080")
	v.SetDefault("app.name", "Academic Service API")
	v.SetDefault("app.contextPath", "/")
	v.SetDefault("app.timezone", "Asia/Jakarta")
	v.SetDefault("app.audience", "")
	v.SetDefault("app.corsAllowedOrigins", []string{"*"})
	v.SetDefault("app.corsAllowedMethods", []string{"POST", "GET", "OPTIONS", "PUT", "DELETE", "PATCH"})
	v.SetDefault("app.corsAllowedHeaders", []string{
		"Content-Type",
		"Authorization",
		"X-Client-ID",
		"X-Client-Id",
		"X-Request-ID",
		"X-Request-Id",
		"X-Correlation-ID",
		"X-Correlation-Id",
		"X-Trace-ID",
		"X-Trace-Id",
		"X-Signature",
		"X-Timestamp",
		"X-School-ID",
		"X-School-Id",
	})

	// Database defaults
	v.SetDefault("database.type", "postgres")
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", "5432")
	v.SetDefault("database.name", "academic_db")
	v.SetDefault("database.user", "postgres")
	v.SetDefault("database.password", "")
	v.SetDefault("database.pool.maxOpen", 25)
	v.SetDefault("database.pool.maxIdle", 10)
	v.SetDefault("database.pool.maxLifetime", 300)
	v.SetDefault("database.pool.maxIdleTime", 60)
	v.SetDefault("database.slowThreshold", 200)
	v.SetDefault("database.logLevel", "warn")

	// Redis defaults
	v.SetDefault("redis.host", "localhost:6379")
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)

	// Security defaults
	v.SetDefault("security.secretKey", "default-secret-key")
	v.SetDefault("security.publicClientId", "public-client")
	v.SetDefault("security.publicClientSecret", "public-secret")
	v.SetDefault("security.publicSkewSeconds", 300)

	// Minio defaults
	v.SetDefault("minio.endpoint", "localhost:9000")
	v.SetDefault("minio.bucket", "academic-bucket")
	v.SetDefault("minio.accessKey", "minioadmin")
	v.SetDefault("minio.secretKey", "minioadmin")
	v.SetDefault("minio.ssl", false)

	// Docx defaults
	v.SetDefault("docx.engineUrl", "http://localhost:5000")

	// Tripay defaults
	v.SetDefault("tripay.baseUrl", "https://tripay.co.id/api-sandbox/")

	// Kafka topic defaults (sinau.* naming)
	v.SetDefault("kafka.eventTopics.identityUserTopic", "sinau.identity.user")
	v.SetDefault("kafka.eventTopics.tenantSchoolTopic", "sinau.tenant.school")
	v.SetDefault("kafka.eventTopics.academicStudentTopic", "sinau.academic.student")
	v.SetDefault("kafka.eventTopics.academicClassTopic", "sinau.academic.class")
	v.SetDefault("kafka.eventTopics.academicTeacherTopic", "sinau.academic.teacher")
	v.SetDefault("kafka.eventTopics.cbtExamTopic", "sinau.cbt.exam")
	v.SetDefault("kafka.eventTopics.cbtSessionTopic", "sinau.cbt.session")
	v.SetDefault("kafka.eventTopics.cbtAttemptTopic", "sinau.cbt.attempt")
	v.SetDefault("kafka.eventTopics.auditActivityTopic", "sinau.audit.activity")
	v.SetDefault("kafka.eventTopics.paymentTopic", "sinau.payment")
	v.SetDefault("kafka.eventTopics.billingTopic", "sinau.billing.subscription")

	// Inter-service URLs (local dev defaults)
	v.SetDefault("services.identityBaseUrl", "http://localhost:8081")
	v.SetDefault("services.tenantBaseUrl", "http://localhost:8082")
	v.SetDefault("services.academicBaseUrl", "http://localhost:8083")
	v.SetDefault("services.billingBaseUrl", "http://localhost:8085")
}

// Get returns the loaded configuration (Load must be called first)
func Get() *Config {
	if config == nil {
		return Load()
	}
	return config
}

// GetDocx returns docx configuration
func GetDocx() *DocxConfig {
	return &Get().Docx
}

// GetApp returns app configuration
func GetApp() *AppConfig {
	return &Get().App
}

// GetDatabase returns database configuration
func GetDatabase() *DatabaseConfig {
	return &Get().Database
}

// GetRedis returns Redis configuration
func GetRedis() *RedisConfig {
	return &Get().Redis
}

// GetSecurity returns security configuration
func GetSecurity() *SecurityConfig {
	return &Get().Security
}

// GetMinio returns MinIO configuration
func GetMinio() *MinioConfig {
	return &Get().Minio
}

// GetTripay returns Tripay configuration
func GetTripay() *TripayConfig {
	return &Get().Tripay
}
