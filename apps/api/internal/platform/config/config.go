// Package config loads strongly typed process configuration.
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config is the full Aura API runtime configuration.
type Config struct {
	HTTP       HTTPConfig       `mapstructure:"http"`
	Logging    LoggingConfig    `mapstructure:"logging"`
	Database   DatabaseConfig   `mapstructure:"database"`
	Cache      CacheConfig      `mapstructure:"cache"`
	Auth       AuthConfig       `mapstructure:"auth"`
	SMTP       SMTPConfig       `mapstructure:"smtp"`
	OAuth      OAuthConfig      `mapstructure:"oauth"`
	Permission PermissionConfig `mapstructure:"permission"`
	NATS       NATSConfig       `mapstructure:"nats"`
	Realtime   RealtimeConfig   `mapstructure:"realtime"`
	Supported  SupportedConfig  `mapstructure:"supported"`
	Web        WebConfig        `mapstructure:"web"`
}

// PermissionConfig controls the external authorization database.
type PermissionConfig struct {
	Enabled           bool   `mapstructure:"enabled"`
	Endpoint          string `mapstructure:"endpoint"`
	PresharedKey      string `mapstructure:"preshared_key"`
	Insecure          bool   `mapstructure:"insecure"`
	BootstrapSchema   bool   `mapstructure:"bootstrap_schema"`
	DevHTTPAPIEnabled bool   `mapstructure:"dev_http_api_enabled"`
}

// HTTPConfig controls the Fiber listener.
type HTTPConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	ShutdownTimeout string `mapstructure:"shutdown_timeout"`
}

// Addr returns the host:port address used by Fiber.
func (c HTTPConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// ShutdownTimeoutDuration parses the graceful shutdown timeout.
func (c HTTPConfig) ShutdownTimeoutDuration() (time.Duration, error) {
	timeout, err := time.ParseDuration(c.ShutdownTimeout)
	if err != nil {
		return 0, fmt.Errorf("parse http.shutdown_timeout: %w", err)
	}
	return timeout, nil
}

// LoggingConfig controls zerolog and optional file rotation.
type LoggingConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	FilePath   string `mapstructure:"file_path"`
	MaxSizeMB  int    `mapstructure:"max_size_mb"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAgeDays int    `mapstructure:"max_age_days"`
	Compress   bool   `mapstructure:"compress"`
}

// DatabaseConfig controls Ent database connectivity.
type DatabaseConfig struct {
	Driver string `mapstructure:"driver"`
	DSN    string `mapstructure:"dsn"`
}

// CacheConfig controls Dragonfly/Redis-compatible cache connectivity.
type CacheConfig struct {
	Addr      string `mapstructure:"addr"`
	Password  string `mapstructure:"password"`
	DB        int    `mapstructure:"db"`
	KeyPrefix string `mapstructure:"key_prefix"`
}

// AuthConfig controls identity token and cookie behavior.
type AuthConfig struct {
	AccessTokenTTL     string `mapstructure:"access_token_ttl"`
	RefreshTokenTTL    string `mapstructure:"refresh_token_ttl"`
	EmailCodeTTL       string `mapstructure:"email_code_ttl"`
	EmailCodeRateLimit int    `mapstructure:"email_code_rate_limit"`
	EmailCodeWindow    string `mapstructure:"email_code_window"`
	OAuthStateTTL      string `mapstructure:"oauth_state_ttl"`
	JWTIssuer          string `mapstructure:"jwt_issuer"`
	JWTSecret          string `mapstructure:"jwt_secret"`
	CookieName         string `mapstructure:"cookie_name"`
	CookieSecure       bool   `mapstructure:"cookie_secure"`
}

// AccessTokenTTLDuration parses the access token TTL.
func (c AuthConfig) AccessTokenTTLDuration() (time.Duration, error) {
	return parseDuration("auth.access_token_ttl", c.AccessTokenTTL)
}

// RefreshTokenTTLDuration parses the refresh token TTL.
func (c AuthConfig) RefreshTokenTTLDuration() (time.Duration, error) {
	return parseDuration("auth.refresh_token_ttl", c.RefreshTokenTTL)
}

// EmailCodeTTLDuration parses the email code TTL.
func (c AuthConfig) EmailCodeTTLDuration() (time.Duration, error) {
	return parseDuration("auth.email_code_ttl", c.EmailCodeTTL)
}

// EmailCodeWindowDuration parses the email code rate-limit window.
func (c AuthConfig) EmailCodeWindowDuration() (time.Duration, error) {
	return parseDuration("auth.email_code_window", c.EmailCodeWindow)
}

// OAuthStateTTLDuration parses the OAuth state TTL.
func (c AuthConfig) OAuthStateTTLDuration() (time.Duration, error) {
	return parseDuration("auth.oauth_state_ttl", c.OAuthStateTTL)
}

// SMTPConfig controls outbound authentication email.
type SMTPConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	From     string `mapstructure:"from"`
	StartTLS bool   `mapstructure:"start_tls"`
}

// Addr returns the host:port address used by SMTP.
func (c SMTPConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// OAuthConfig lists configured OAuth/OIDC providers.
type OAuthConfig struct {
	Providers []OAuthProviderConfig `mapstructure:"providers"`
}

// OAuthProviderConfig controls one OAuth/OIDC provider.
type OAuthProviderConfig struct {
	Name         string   `mapstructure:"name"`
	ClientID     string   `mapstructure:"client_id"`
	ClientSecret string   `mapstructure:"client_secret"`
	AuthURL      string   `mapstructure:"auth_url"`
	TokenURL     string   `mapstructure:"token_url"`
	UserInfoURL  string   `mapstructure:"userinfo_url"`
	RedirectURL  string   `mapstructure:"redirect_url"`
	Scopes       []string `mapstructure:"scopes"`
}

// NATSConfig controls internal async messaging.
type NATSConfig struct {
	URL string `mapstructure:"url"`
}

// RealtimeConfig controls backend access to Centrifugo.
type RealtimeConfig struct {
	Endpoint string `mapstructure:"endpoint"`
	APIKey   string `mapstructure:"api_key"`
}

// SupportedConfig lists product-level supported locale codes.
type SupportedConfig struct {
	Locales []string `mapstructure:"locales"`
}

// WebConfig controls frontend redirect targets used by browser auth flows.
type WebConfig struct {
	BaseURL string `mapstructure:"base_url"`
}

// Load reads configuration from defaults, an optional file, and AURA_* env vars.
func Load(path string) (Config, error) {
	v := viper.New()
	v.SetEnvPrefix("AURA")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("http.host", "127.0.0.1")
	v.SetDefault("http.port", 8080)
	v.SetDefault("http.shutdown_timeout", "10s")
	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.format", "console")
	v.SetDefault("logging.max_size_mb", 100)
	v.SetDefault("logging.max_backups", 3)
	v.SetDefault("logging.max_age_days", 28)
	v.SetDefault("database.driver", "postgres")
	v.SetDefault("database.dsn", "postgres://aura:aura@127.0.0.1:5432/aura?sslmode=disable")
	v.SetDefault("cache.addr", "127.0.0.1:6379")
	v.SetDefault("cache.db", 0)
	v.SetDefault("cache.key_prefix", "aura:dev")
	v.SetDefault("auth.access_token_ttl", "15m")
	v.SetDefault("auth.refresh_token_ttl", "720h")
	v.SetDefault("auth.email_code_ttl", "10m")
	v.SetDefault("auth.email_code_rate_limit", 5)
	v.SetDefault("auth.email_code_window", "1h")
	v.SetDefault("auth.oauth_state_ttl", "10m")
	v.SetDefault("auth.jwt_issuer", "aura-api")
	v.SetDefault("auth.jwt_secret", "dev-only-change-me")
	v.SetDefault("auth.cookie_name", "aura_refresh")
	v.SetDefault("permission.enabled", false)
	v.SetDefault("permission.endpoint", "127.0.0.1:50051")
	v.SetDefault("permission.preshared_key", "dev-spicedb-key-change-me")
	v.SetDefault("permission.insecure", true)
	v.SetDefault("permission.bootstrap_schema", true)
	v.SetDefault("permission.dev_http_api_enabled", false)
	v.SetDefault("smtp.host", "127.0.0.1")
	v.SetDefault("smtp.port", 1025)
	v.SetDefault("smtp.from", "Aura <no-reply@aura.local>")
	v.SetDefault("web.base_url", "http://127.0.0.1:5173")
	v.SetDefault("nats.url", "nats://127.0.0.1:4222")
	v.SetDefault("realtime.endpoint", "http://127.0.0.1:8000/api")
	v.SetDefault("supported.locales", []string{"zh-CN", "en-US"})

	if path != "" {
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}

	return cfg, nil
}

func parseDuration(name, value string) (time.Duration, error) {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}
	return duration, nil
}
