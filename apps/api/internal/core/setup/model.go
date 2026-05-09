package setup

import "time"

const (
	StepStatusDone    = "done"
	StepStatusCurrent = "current"
	StepStatusPending = "pending"
)

// SMTPSettings contains the operational outbound email server configuration.
type SMTPSettings struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	From     string `json:"from"`
	StartTLS bool   `json:"start_tls"`
}

// PublicSMTPSettings is safe to return to the browser.
type PublicSMTPSettings struct {
	Configured  bool   `json:"configured"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username,omitempty"`
	From        string `json:"from"`
	StartTLS    bool   `json:"start_tls"`
	PasswordSet bool   `json:"password_set"`
}

// OAuthSettings contains one enterprise OIDC/OAuth2 provider configured at runtime.
type OAuthSettings struct {
	Enabled      bool     `json:"enabled"`
	Name         string   `json:"name"`
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret,omitempty"`
	AuthURL      string   `json:"auth_url"`
	TokenURL     string   `json:"token_url"`
	UserInfoURL  string   `json:"userinfo_url"`
	RedirectURL  string   `json:"redirect_url"`
	Scopes       []string `json:"scopes"`
}

// PublicOAuthSettings is safe to return to the browser.
type PublicOAuthSettings struct {
	Configured      bool     `json:"configured"`
	Enabled         bool     `json:"enabled"`
	Name            string   `json:"name"`
	ClientID        string   `json:"client_id"`
	ClientSecretSet bool     `json:"client_secret_set"`
	AuthURL         string   `json:"auth_url"`
	TokenURL        string   `json:"token_url"`
	UserInfoURL     string   `json:"userinfo_url"`
	RedirectURL     string   `json:"redirect_url"`
	Scopes          []string `json:"scopes"`
}

// InstallationSettings contains product-level initial settings.
type InstallationSettings struct {
	ProductName   string `json:"product_name"`
	DefaultLocale string `json:"default_locale"`
}

// State is the persisted initialization state.
type State struct {
	Initialized     bool
	CompletedAt     *time.Time
	Installation    InstallationSettings
	SMTP            SMTPSettings
	SMTPConfigured  bool
	OAuth           OAuthSettings
	OAuthConfigured bool
}

// Status is the API-facing initialization status.
type Status struct {
	Initialized   bool                 `json:"initialized"`
	CompletedAt   *time.Time           `json:"completed_at,omitempty"`
	Installation  InstallationSettings `json:"installation"`
	SMTP          PublicSMTPSettings   `json:"smtp"`
	OAuth         PublicOAuthSettings  `json:"oauth"`
	RequiredSteps []string             `json:"required_steps"`
	Steps         []Step               `json:"steps"`
}

// Step represents one setup section in the first-run flow.
type Step struct {
	Key    string `json:"key"`
	Status string `json:"status"`
}

// TestEmailCommand validates a submitted SMTP server by sending one message.
type TestEmailCommand struct {
	SMTP      SMTPSettings
	Recipient string
	Locale    string
}

// CompleteCommand finalizes the first-run setup.
type CompleteCommand struct {
	Installation InstallationSettings
	SMTP         SMTPSettings
	OAuth        OAuthSettings
	TestEmail    string
	Locale       string
	Now          time.Time
}

// SaveOAuthCommand updates enterprise OAuth settings after setup.
type SaveOAuthCommand struct {
	OAuth OAuthSettings
	Now   time.Time
}

// SaveSMTPCommand updates the runtime SMTP settings after setup.
type SaveSMTPCommand struct {
	SMTP      SMTPSettings
	TestEmail string
	Locale    string
	Now       time.Time
}
