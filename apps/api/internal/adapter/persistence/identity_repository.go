package persistence

import (
	"context"
	"fmt"
	"time"

	"aura.local/aura/apps/api/internal/core/identity"
	"aura.local/aura/apps/api/internal/ent"
	"aura.local/aura/apps/api/internal/ent/authsession"
	"aura.local/aura/apps/api/internal/ent/oauthidentity"
	"aura.local/aura/apps/api/internal/ent/tenantmembership"
	"aura.local/aura/apps/api/internal/ent/user"
)

// IdentityRepository persists identity state with Ent.
type IdentityRepository struct {
	client *ent.Client
}

// NewIdentityRepository creates an identity repository.
func NewIdentityRepository(client *ent.Client) *IdentityRepository {
	return &IdentityRepository{client: client}
}

// CreateTenantOwner creates the initial tenant owner account.
func (r *IdentityRepository) CreateTenantOwner(ctx context.Context, params identity.RegisterTenantOwnerParams) (identity.AuthSubject, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return identity.AuthSubject{}, err
	}
	defer rollback(tx)

	tenant, err := tx.Tenant.Create().
		SetName(params.TenantName).
		SetCreatedAt(params.Now).
		SetUpdatedAt(params.Now).
		Save(ctx)
	if err != nil {
		return identity.AuthSubject{}, err
	}
	verifiedAt := params.Now
	createdUser, err := tx.User.Create().
		SetEmail(params.Email).
		SetDisplayName(params.DisplayName).
		SetEmailVerifiedAt(verifiedAt).
		SetCreatedAt(params.Now).
		SetUpdatedAt(params.Now).
		Save(ctx)
	if ent.IsConstraintError(err) {
		return identity.AuthSubject{}, identity.ErrEmailAlreadyExists
	}
	if err != nil {
		return identity.AuthSubject{}, err
	}
	if _, err := tx.PasswordCredential.Create().
		SetUserID(createdUser.ID).
		SetPasswordHash(params.PasswordHash).
		SetCreatedAt(params.Now).
		SetUpdatedAt(params.Now).
		Save(ctx); err != nil {
		return identity.AuthSubject{}, err
	}
	if _, err := tx.TenantMembership.Create().
		SetTenantID(tenant.ID).
		SetUserID(createdUser.ID).
		SetRole(identity.MembershipRoleOwner).
		SetStatus(identity.MembershipStatusActive).
		SetCreatedAt(params.Now).
		SetUpdatedAt(params.Now).
		Save(ctx); err != nil {
		return identity.AuthSubject{}, err
	}
	if err := tx.Commit(); err != nil {
		return identity.AuthSubject{}, err
	}
	return identity.AuthSubject{
		UserID: createdUser.ID, TenantID: tenant.ID,
		Email: createdUser.Email, DisplayName: createdUser.DisplayName,
		Role: identity.MembershipRoleOwner,
	}, nil
}

// FindSubjectByEmail returns a subject and password hash for login.
func (r *IdentityRepository) FindSubjectByEmail(ctx context.Context, email string) (identity.AuthSubject, string, bool, error) {
	found, err := r.client.User.Query().
		Where(user.EmailEQ(email)).
		WithPasswordCredentials().
		WithMemberships(func(q *ent.TenantMembershipQuery) {
			q.Where(tenantmembership.StatusEQ(identity.MembershipStatusActive))
		}).
		Only(ctx)
	if ent.IsNotFound(err) {
		return identity.AuthSubject{}, "", false, identity.ErrInvalidCredentials
	}
	if err != nil {
		return identity.AuthSubject{}, "", false, err
	}
	subject, err := subjectFromUser(found)
	if err != nil {
		return identity.AuthSubject{}, "", false, err
	}
	passwordHash := ""
	if len(found.Edges.PasswordCredentials) > 0 {
		passwordHash = found.Edges.PasswordCredentials[0].PasswordHash
	}
	return subject, passwordHash, found.EmailVerifiedAt != nil, nil
}

// FindOrCreateOAuthSubject returns a subject for a verified OAuth profile.
func (r *IdentityRepository) FindOrCreateOAuthSubject(ctx context.Context, params identity.OAuthUserParams) (identity.AuthSubject, error) {
	if params.Provider == "" || params.Subject == "" {
		return identity.AuthSubject{}, identity.ErrInvalidCredentials
	}
	binding, err := r.client.OAuthIdentity.Query().
		Where(oauthidentity.ProviderEQ(params.Provider), oauthidentity.SubjectEQ(params.Subject)).
		Only(ctx)
	if err == nil {
		return r.subjectForUser(ctx, binding.UserID, "")
	}
	if !ent.IsNotFound(err) {
		return identity.AuthSubject{}, err
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return identity.AuthSubject{}, err
	}
	defer rollback(tx)

	existing, err := tx.User.Query().
		Where(user.EmailEQ(params.Email)).
		WithMemberships(func(q *ent.TenantMembershipQuery) {
			q.Where(tenantmembership.StatusEQ(identity.MembershipStatusActive))
		}).
		Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return identity.AuthSubject{}, err
	}

	var subject identity.AuthSubject
	if existing == nil {
		tenant, err := tx.Tenant.Create().
			SetName(identity.TenantNameFromEmail(params.Email)).
			SetCreatedAt(params.Now).
			SetUpdatedAt(params.Now).
			Save(ctx)
		if err != nil {
			return identity.AuthSubject{}, err
		}
		verifiedAt := params.Now
		existing, err = tx.User.Create().
			SetEmail(params.Email).
			SetDisplayName(params.DisplayName).
			SetEmailVerifiedAt(verifiedAt).
			SetCreatedAt(params.Now).
			SetUpdatedAt(params.Now).
			Save(ctx)
		if err != nil {
			return identity.AuthSubject{}, err
		}
		if _, err := tx.TenantMembership.Create().
			SetTenantID(tenant.ID).
			SetUserID(existing.ID).
			SetRole(identity.MembershipRoleOwner).
			SetStatus(identity.MembershipStatusActive).
			SetCreatedAt(params.Now).
			SetUpdatedAt(params.Now).
			Save(ctx); err != nil {
			return identity.AuthSubject{}, err
		}
		subject = identity.AuthSubject{UserID: existing.ID, TenantID: tenant.ID, Email: existing.Email, DisplayName: existing.DisplayName, Role: identity.MembershipRoleOwner}
	} else {
		subject, err = subjectFromUser(existing)
		if err != nil {
			return identity.AuthSubject{}, err
		}
	}

	if _, err := tx.OAuthIdentity.Create().
		SetUserID(existing.ID).
		SetProvider(params.Provider).
		SetSubject(params.Subject).
		SetEmail(params.Email).
		SetCreatedAt(params.Now).
		SetUpdatedAt(params.Now).
		Save(ctx); err != nil {
		return identity.AuthSubject{}, err
	}
	if err := tx.Commit(); err != nil {
		return identity.AuthSubject{}, err
	}
	return subject, nil
}

// RecordEmailChallenge records email-code issuance.
func (r *IdentityRepository) RecordEmailChallenge(ctx context.Context, email, purpose, codeHash string, expiresAt, now time.Time) error {
	_, err := r.client.EmailVerificationChallenge.Create().
		SetEmail(email).
		SetPurpose(purpose).
		SetCodeHash(codeHash).
		SetExpiresAt(expiresAt).
		SetCreatedAt(now).
		Save(ctx)
	return err
}

// CreateSession persists a session.
func (r *IdentityRepository) CreateSession(ctx context.Context, session identity.AuthSession) error {
	create := r.client.AuthSession.Create().
		SetID(session.ID).
		SetUserID(session.UserID).
		SetTenantID(session.TenantID).
		SetRefreshTokenHash(session.RefreshTokenHash).
		SetStatus(session.Status).
		SetExpiresAt(session.ExpiresAt).
		SetCreatedAt(session.CreatedAt).
		SetLastSeenAt(session.LastSeenAt)
	if session.UserAgent != "" {
		create.SetUserAgent(session.UserAgent)
	}
	if session.IPAddress != "" {
		create.SetIPAddress(session.IPAddress)
	}
	_, err := create.Save(ctx)
	return err
}

// GetSessionByRefreshHash returns a session by refresh-token proof.
func (r *IdentityRepository) GetSessionByRefreshHash(ctx context.Context, refreshHash string) (identity.AuthSession, identity.AuthSubject, error) {
	found, err := r.client.AuthSession.Query().
		Where(authsession.RefreshTokenHashEQ(refreshHash)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return identity.AuthSession{}, identity.AuthSubject{}, identity.ErrSessionUnavailable
	}
	if err != nil {
		return identity.AuthSession{}, identity.AuthSubject{}, err
	}
	subject, err := r.subjectForUser(ctx, found.UserID, found.TenantID)
	if err != nil {
		return identity.AuthSession{}, identity.AuthSubject{}, err
	}
	return sessionFromEnt(found), subject, nil
}

// GetSession returns a session by ID.
func (r *IdentityRepository) GetSession(ctx context.Context, sessionID string) (identity.AuthSession, identity.AuthSubject, error) {
	found, err := r.client.AuthSession.Get(ctx, sessionID)
	if ent.IsNotFound(err) {
		return identity.AuthSession{}, identity.AuthSubject{}, identity.ErrSessionUnavailable
	}
	if err != nil {
		return identity.AuthSession{}, identity.AuthSubject{}, err
	}
	subject, err := r.subjectForUser(ctx, found.UserID, found.TenantID)
	if err != nil {
		return identity.AuthSession{}, identity.AuthSubject{}, err
	}
	return sessionFromEnt(found), subject, nil
}

// RotateSessionRefresh rotates the persisted refresh-token proof.
func (r *IdentityRepository) RotateSessionRefresh(ctx context.Context, sessionID, refreshHash string, expiresAt, now time.Time) error {
	_, err := r.client.AuthSession.UpdateOneID(sessionID).
		SetRefreshTokenHash(refreshHash).
		SetExpiresAt(expiresAt).
		SetLastSeenAt(now).
		Save(ctx)
	if ent.IsNotFound(err) {
		return identity.ErrSessionUnavailable
	}
	return err
}

// RevokeSession marks a session revoked.
func (r *IdentityRepository) RevokeSession(ctx context.Context, sessionID string, now time.Time) error {
	_, err := r.client.AuthSession.UpdateOneID(sessionID).
		SetStatus(identity.SessionStatusRevoked).
		SetRevokedAt(now).
		SetLastSeenAt(now).
		Save(ctx)
	if ent.IsNotFound(err) {
		return identity.ErrSessionUnavailable
	}
	return err
}

func (r *IdentityRepository) subjectForUser(ctx context.Context, userID, tenantID string) (identity.AuthSubject, error) {
	membershipQuery := func(q *ent.TenantMembershipQuery) {
		q.Where(tenantmembership.StatusEQ(identity.MembershipStatusActive))
		if tenantID != "" {
			q.Where(tenantmembership.TenantIDEQ(tenantID))
		}
	}
	found, err := r.client.User.Query().
		Where(user.IDEQ(userID)).
		WithMemberships(membershipQuery).
		Only(ctx)
	if ent.IsNotFound(err) {
		return identity.AuthSubject{}, identity.ErrInvalidCredentials
	}
	if err != nil {
		return identity.AuthSubject{}, err
	}
	return subjectFromUser(found)
}

func subjectFromUser(found *ent.User) (identity.AuthSubject, error) {
	if len(found.Edges.Memberships) == 0 {
		return identity.AuthSubject{}, fmt.Errorf("user %s has no active tenant membership", found.ID)
	}
	membership := found.Edges.Memberships[0]
	return identity.AuthSubject{
		UserID: found.ID, TenantID: membership.TenantID, Email: found.Email,
		DisplayName: found.DisplayName, Role: membership.Role,
	}, nil
}

func sessionFromEnt(found *ent.AuthSession) identity.AuthSession {
	session := identity.AuthSession{
		ID: found.ID, UserID: found.UserID, TenantID: found.TenantID,
		RefreshTokenHash: found.RefreshTokenHash, Status: found.Status,
		ExpiresAt: found.ExpiresAt, CreatedAt: found.CreatedAt,
		LastSeenAt: found.LastSeenAt, RevokedAt: found.RevokedAt,
	}
	if found.UserAgent != nil {
		session.UserAgent = *found.UserAgent
	}
	if found.IPAddress != nil {
		session.IPAddress = *found.IPAddress
	}
	return session
}

func rollback(tx *ent.Tx) {
	_ = tx.Rollback()
}
