package config

// ServicesConfig holds base URLs for inter-service HTTP calls.
type ServicesConfig struct {
	IdentityBaseURL string `mapstructure:"identityBaseUrl"`
	TenantBaseURL   string `mapstructure:"tenantBaseUrl"`
	AcademicBaseURL string `mapstructure:"academicBaseUrl"`
	BillingBaseURL  string `mapstructure:"billingBaseUrl"`
	InternalAPIKey  string `mapstructure:"internalApiKey"`
}
