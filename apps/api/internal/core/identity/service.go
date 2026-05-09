package identity

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// ServiceConfig controls identity use-case behavior.
type ServiceConfig struct {
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	EmailCodeTTL       time.Duration
	EmailCodeRateLimit int
	EmailCodeWindow    time.Duration
	OAuthStateTTL      time.Duration
}

// Service owns identity use cases while delegating side effects to ports.
type Service struct {
	repo   Repository
	hot    HotStore
	mailer Mailer
	hasher PasswordHasher
	tokens TokenIssuer
	random RandomSource
	oauth  OAuthRegistry
	config ServiceConfig
	now    func() time.Time
}

// NewService creates an identity service with explicit dependencies.
func NewService(repo Repository, hot HotStore, mailer Mailer, hasher PasswordHasher, tokens TokenIssuer, random RandomSource, oauth OAuthRegistry, config ServiceConfig) *Service {
	if config.AccessTokenTTL == 0 {
		config.AccessTokenTTL = 15 * time.Minute
	}
	if config.RefreshTokenTTL == 0 {
		config.RefreshTokenTTL = 30 * 24 * time.Hour
	}
	if config.EmailCodeTTL == 0 {
		config.EmailCodeTTL = 10 * time.Minute
	}
	if config.EmailCodeRateLimit == 0 {
		config.EmailCodeRateLimit = 5
	}
	if config.EmailCodeWindow == 0 {
		config.EmailCodeWindow = time.Hour
	}
	if config.OAuthStateTTL == 0 {
		config.OAuthStateTTL = 10 * time.Minute
	}

	return &Service{
		repo: repo, hot: hot, mailer: mailer, hasher: hasher,
		tokens: tokens, random: random, oauth: oauth, config: config,
		now: time.Now,
	}
}

// RequestEmailCode sends a verification code for registration or passwordless login.
func (s *Service) RequestEmailCode(ctx context.Context, email, purpose, locale string) error {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return ErrInvalidCredentials
	}
	purpose = normalizePurpose(purpose)

	allowed, err := s.hot.AllowEmailCode(ctx, normalized, purpose, s.config.EmailCodeRateLimit, s.config.EmailCodeWindow)
	if err != nil {
		return fmt.Errorf("rate limit email code: %w", err)
	}
	if !allowed {
		return ErrRateLimited
	}

	code, err := s.random.Digits(6)
	if err != nil {
		return fmt.Errorf("generate email code: %w", err)
	}
	hash := HashProof(code)
	now := s.now().UTC()
	expiresAt := now.Add(s.config.EmailCodeTTL)
	if err := s.repo.RecordEmailChallenge(ctx, normalized, purpose, hash, expiresAt, now); err != nil {
		return fmt.Errorf("record email challenge: %w", err)
	}
	if err := s.hot.StoreEmailCode(ctx, normalized, purpose, hash, s.config.EmailCodeTTL); err != nil {
		return fmt.Errorf("store email code: %w", err)
	}
	if err := s.mailer.SendVerificationCode(ctx, normalized, code, purpose, locale); err != nil {
		return fmt.Errorf("send email code: %w", err)
	}
	return nil
}

// Register verifies an email code, creates a tenant owner, and starts a session.
func (s *Service) Register(ctx context.Context, cmd RegisterCommand) (AuthResult, error) {
	email, err := NormalizeEmail(cmd.Email)
	if err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	if err := ValidatePassword(cmd.Password); err != nil {
		return AuthResult{}, err
	}
	ok, err := s.hot.ConsumeEmailCode(ctx, email, EmailCodePurposeRegister, HashProof(strings.TrimSpace(cmd.Code)))
	if err != nil {
		return AuthResult{}, fmt.Errorf("consume email code: %w", err)
	}
	if !ok {
		return AuthResult{}, ErrInvalidOrExpiredCode
	}
	passwordHash, err := s.hasher.Hash(cmd.Password)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash password: %w", err)
	}
	now := s.now().UTC()
	subject, err := s.repo.CreateTenantOwner(ctx, RegisterTenantOwnerParams{
		Email: email, DisplayName: fallback(cmd.Name, email),
		TenantName:   fallback(cmd.TenantName, "Aura Workspace"),
		PasswordHash: passwordHash, Now: now,
	})
	if err != nil {
		return AuthResult{}, err
	}
	return s.startSession(ctx, subject, cmd.UserAgent, cmd.IPAddress, now)
}

// LoginPassword verifies credentials and starts a session.
func (s *Service) LoginPassword(ctx context.Context, cmd LoginPasswordCommand) (AuthResult, error) {
	email, err := NormalizeEmail(cmd.Email)
	if err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	subject, passwordHash, verified, err := s.repo.FindSubjectByEmail(ctx, email)
	if err != nil {
		return AuthResult{}, err
	}
	if passwordHash == "" || !s.hasher.Compare(passwordHash, cmd.Password) {
		return AuthResult{}, ErrInvalidCredentials
	}
	if !verified {
		return AuthResult{}, ErrEmailNotVerified
	}
	return s.startSession(ctx, subject, cmd.UserAgent, cmd.IPAddress, s.now().UTC())
}

// LoginEmailCode verifies a code and starts a passwordless session.
func (s *Service) LoginEmailCode(ctx context.Context, cmd LoginEmailCodeCommand) (AuthResult, error) {
	email, err := NormalizeEmail(cmd.Email)
	if err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	ok, err := s.hot.ConsumeEmailCode(ctx, email, EmailCodePurposeLogin, HashProof(strings.TrimSpace(cmd.Code)))
	if err != nil {
		return AuthResult{}, fmt.Errorf("consume email code: %w", err)
	}
	if !ok {
		return AuthResult{}, ErrInvalidOrExpiredCode
	}
	subject, _, verified, err := s.repo.FindSubjectByEmail(ctx, email)
	if err != nil {
		return AuthResult{}, err
	}
	if !verified {
		return AuthResult{}, ErrEmailNotVerified
	}
	return s.startSession(ctx, subject, cmd.UserAgent, cmd.IPAddress, s.now().UTC())
}

// OAuthStart creates a provider redirect URL and stores PKCE state.
func (s *Service) OAuthStart(ctx context.Context, providerName string) (string, error) {
	provider, ok := s.oauth.Provider(providerName)
	if !ok {
		return "", ErrInvalidCredentials
	}
	state, err := s.random.Token(32)
	if err != nil {
		return "", fmt.Errorf("generate oauth state: %w", err)
	}
	verifier, err := s.random.Token(32)
	if err != nil {
		return "", fmt.Errorf("generate oauth verifier: %w", err)
	}
	if err := s.hot.StoreOAuthState(ctx, state, OAuthState{Provider: providerName, Verifier: verifier}, s.config.OAuthStateTTL); err != nil {
		return "", fmt.Errorf("store oauth state: %w", err)
	}
	return provider.AuthURL(state, verifier), nil
}

// OAuthCallback completes an OAuth callback and starts a session.
func (s *Service) OAuthCallback(ctx context.Context, cmd OAuthCallbackCommand) (AuthResult, error) {
	state, ok, err := s.hot.TakeOAuthState(ctx, cmd.State)
	if err != nil {
		return AuthResult{}, fmt.Errorf("take oauth state: %w", err)
	}
	if !ok || state.Provider != cmd.Provider {
		return AuthResult{}, ErrOAuthStateInvalid
	}
	provider, ok := s.oauth.Provider(cmd.Provider)
	if !ok {
		return AuthResult{}, ErrOAuthStateInvalid
	}
	profile, err := provider.ExchangeProfile(ctx, cmd.Code, state.Verifier)
	if err != nil {
		return AuthResult{}, fmt.Errorf("exchange oauth profile: %w", err)
	}
	if !profile.EmailVerified {
		return AuthResult{}, ErrOAuthProfileUnverified
	}
	email, err := NormalizeEmail(profile.Email)
	if err != nil {
		return AuthResult{}, ErrOAuthProfileUnverified
	}
	now := s.now().UTC()
	subject, err := s.repo.FindOrCreateOAuthSubject(ctx, OAuthUserParams{
		Provider: cmd.Provider, Subject: profile.Subject, Email: email,
		DisplayName: fallback(profile.DisplayName, email), Now: now,
	})
	if err != nil {
		return AuthResult{}, err
	}
	return s.startSession(ctx, subject, cmd.UserAgent, cmd.IPAddress, now)
}

// Refresh rotates a refresh token and returns a new access token.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (AuthResult, error) {
	if refreshToken == "" {
		return AuthResult{}, ErrSessionUnavailable
	}
	now := s.now().UTC()
	session, subject, err := s.repo.GetSessionByRefreshHash(ctx, HashProof(refreshToken))
	if err != nil {
		return AuthResult{}, err
	}
	if session.Status != SessionStatusActive || session.ExpiresAt.Before(now) {
		return AuthResult{}, ErrSessionRevoked
	}
	newRefresh, err := s.random.Token(32)
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate refresh token: %w", err)
	}
	expiresAt := now.Add(s.config.RefreshTokenTTL)
	if err := s.repo.RotateSessionRefresh(ctx, session.ID, HashProof(newRefresh), expiresAt, now); err != nil {
		return AuthResult{}, fmt.Errorf("rotate session: %w", err)
	}
	session.RefreshTokenHash = HashProof(newRefresh)
	session.ExpiresAt = expiresAt
	session.LastSeenAt = now
	_ = s.hot.DeleteSession(ctx, session.ID)
	if err := s.hot.StoreSession(ctx, session, s.config.RefreshTokenTTL); err != nil {
		return AuthResult{}, fmt.Errorf("store session: %w", err)
	}
	return s.issueAuthResult(subject, session, newRefresh, now)
}

// Logout revokes a refresh-token-backed session.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	session, _, err := s.repo.GetSessionByRefreshHash(ctx, HashProof(refreshToken))
	if err != nil {
		return nil
	}
	now := s.now().UTC()
	if err := s.repo.RevokeSession(ctx, session.ID, now); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return s.hot.DeleteSession(ctx, session.ID)
}

// CurrentSession validates an access token and returns current session state.
func (s *Service) CurrentSession(ctx context.Context, accessToken string) (SessionView, error) {
	claims, err := s.tokens.Validate(accessToken)
	if err != nil {
		return SessionView{}, ErrSessionUnavailable
	}
	session, subject, err := s.repo.GetSession(ctx, claims.SessionID)
	if err != nil {
		return SessionView{}, err
	}
	now := s.now().UTC()
	if session.Status != SessionStatusActive || session.ExpiresAt.Before(now) {
		return SessionView{}, ErrSessionRevoked
	}
	return view(subject, session), nil
}

func (s *Service) startSession(ctx context.Context, subject AuthSubject, userAgent, ipAddress string, now time.Time) (AuthResult, error) {
	refreshToken, err := s.random.Token(32)
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate refresh token: %w", err)
	}
	sessionID, err := s.random.Token(16)
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate session id: %w", err)
	}
	session := AuthSession{
		ID: sessionID, UserID: subject.UserID, TenantID: subject.TenantID,
		RefreshTokenHash: HashProof(refreshToken), Status: SessionStatusActive,
		UserAgent: userAgent, IPAddress: ipAddress,
		CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(s.config.RefreshTokenTTL),
	}
	if err := s.repo.CreateSession(ctx, session); err != nil {
		return AuthResult{}, fmt.Errorf("create session: %w", err)
	}
	if err := s.hot.StoreSession(ctx, session, s.config.RefreshTokenTTL); err != nil {
		return AuthResult{}, fmt.Errorf("store session: %w", err)
	}
	return s.issueAuthResult(subject, session, refreshToken, now)
}

func (s *Service) issueAuthResult(subject AuthSubject, session AuthSession, refreshToken string, now time.Time) (AuthResult, error) {
	accessToken, accessExpiresAt, err := s.tokens.Issue(subject, session.ID, s.config.AccessTokenTTL, now)
	if err != nil {
		return AuthResult{}, fmt.Errorf("issue access token: %w", err)
	}
	return AuthResult{
		AccessToken: accessToken, AccessTokenExpiresAt: accessExpiresAt,
		RefreshToken: refreshToken, RefreshTokenExpiresAt: session.ExpiresAt,
		Session: view(subject, session),
	}, nil
}

func view(subject AuthSubject, session AuthSession) SessionView {
	return SessionView{
		ID: session.ID, UserID: subject.UserID, TenantID: subject.TenantID,
		Email: subject.Email, Name: subject.DisplayName, Role: subject.Role,
		ExpiresAt: session.ExpiresAt,
	}
}

func normalizePurpose(purpose string) string {
	switch purpose {
	case EmailCodePurposeLogin:
		return EmailCodePurposeLogin
	default:
		return EmailCodePurposeRegister
	}
}

func fallback(value, defaultValue string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return defaultValue
	}
	return value
}
