package identity

// RegisterCommand creates a tenant owner after email verification.
type RegisterCommand struct {
	Email      string
	Code       string
	Password   string
	Name       string
	TenantName string
	UserAgent  string
	IPAddress  string
}

// LoginPasswordCommand logs in with email and password.
type LoginPasswordCommand struct {
	Email     string
	Password  string
	UserAgent string
	IPAddress string
}

// LoginEmailCodeCommand logs in with email and code.
type LoginEmailCodeCommand struct {
	Email     string
	Code      string
	UserAgent string
	IPAddress string
}

// OAuthCallbackCommand completes an OAuth provider callback.
type OAuthCallbackCommand struct {
	Provider  string
	State     string
	Code      string
	UserAgent string
	IPAddress string
}
