package persistence

import (
	"context"
	"encoding/json"
	"time"

	"aura.local/aura/apps/api/internal/core/setup"
	"aura.local/aura/apps/api/internal/ent"
	"aura.local/aura/apps/api/internal/ent/systemsetting"
)

const (
	settingKeyInstallation = "setup.installation"
	settingKeySMTP         = "smtp.config"
	settingKeyOAuth        = "oauth.enterprise"
)

// SetupRepository persists first-run and runtime settings with Ent.
type SetupRepository struct {
	client *ent.Client
}

// NewSetupRepository creates a setup repository.
func NewSetupRepository(client *ent.Client) *SetupRepository {
	return &SetupRepository{client: client}
}

// GetState returns the current first-run setup state.
func (r *SetupRepository) GetState(ctx context.Context) (setup.State, error) {
	state := setup.State{
		Installation: setup.InstallationSettings{
			ProductName:   "Aura",
			DefaultLocale: "zh-CN",
		},
	}
	if record, ok, err := r.get(ctx, settingKeyInstallation); err != nil {
		return setup.State{}, err
	} else if ok {
		var payload installationRecord
		if err := json.Unmarshal([]byte(record.Value), &payload); err != nil {
			return setup.State{}, err
		}
		state.Initialized = !payload.CompletedAt.IsZero()
		if state.Initialized {
			completedAt := payload.CompletedAt
			state.CompletedAt = &completedAt
		}
		state.Installation = setup.InstallationSettings{
			ProductName:   payload.ProductName,
			DefaultLocale: payload.DefaultLocale,
		}
	}

	smtp, ok, err := r.LoadSMTPSettings(ctx)
	if err != nil {
		return setup.State{}, err
	}
	state.SMTP = smtp
	state.SMTPConfigured = ok
	oauth, ok, err := r.LoadOAuthSettings(ctx)
	if err != nil {
		return setup.State{}, err
	}
	state.OAuth = oauth
	state.OAuthConfigured = ok
	return state, nil
}

// LoadSMTPSettings returns the stored runtime SMTP settings.
func (r *SetupRepository) LoadSMTPSettings(ctx context.Context) (setup.SMTPSettings, bool, error) {
	record, ok, err := r.get(ctx, settingKeySMTP)
	if err != nil || !ok {
		return setup.SMTPSettings{}, false, err
	}
	var settings setup.SMTPSettings
	if err := json.Unmarshal([]byte(record.Value), &settings); err != nil {
		return setup.SMTPSettings{}, false, err
	}
	return settings, true, nil
}

// LoadOAuthSettings returns the stored enterprise OAuth settings.
func (r *SetupRepository) LoadOAuthSettings(ctx context.Context) (setup.OAuthSettings, bool, error) {
	record, ok, err := r.get(ctx, settingKeyOAuth)
	if err != nil || !ok {
		return setup.OAuthSettings{}, false, err
	}
	var settings setup.OAuthSettings
	if err := json.Unmarshal([]byte(record.Value), &settings); err != nil {
		return setup.OAuthSettings{}, false, err
	}
	return settings, true, nil
}

// SaveInitialSetup stores SMTP settings and completes first-run setup.
func (r *SetupRepository) SaveInitialSetup(ctx context.Context, installation setup.InstallationSettings, smtp setup.SMTPSettings, oauth setup.OAuthSettings, now time.Time) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer rollback(tx)

	if err := upsertSetting(ctx, tx, settingKeySMTP, smtp, true, now); err != nil {
		return err
	}
	if oauth.Enabled {
		if err := upsertSetting(ctx, tx, settingKeyOAuth, oauth, true, now); err != nil {
			return err
		}
	}
	record := installationRecord{
		ProductName:   installation.ProductName,
		DefaultLocale: installation.DefaultLocale,
		CompletedAt:   now,
	}
	if err := upsertSetting(ctx, tx, settingKeyInstallation, record, false, now); err != nil {
		return err
	}
	return tx.Commit()
}

// SaveSMTPSettings stores runtime SMTP settings after setup.
func (r *SetupRepository) SaveSMTPSettings(ctx context.Context, smtp setup.SMTPSettings, now time.Time) error {
	if smtp.Password == "" {
		existing, ok, err := r.LoadSMTPSettings(ctx)
		if err != nil {
			return err
		}
		if ok {
			smtp.Password = existing.Password
		}
	}
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer rollback(tx)
	if err := upsertSetting(ctx, tx, settingKeySMTP, smtp, true, now); err != nil {
		return err
	}
	return tx.Commit()
}

// SaveOAuthSettings stores runtime enterprise OAuth settings after setup.
func (r *SetupRepository) SaveOAuthSettings(ctx context.Context, oauth setup.OAuthSettings, now time.Time) error {
	if oauth.Enabled && oauth.ClientSecret == "" {
		existing, ok, err := r.LoadOAuthSettings(ctx)
		if err != nil {
			return err
		}
		if ok {
			oauth.ClientSecret = existing.ClientSecret
		}
	}
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer rollback(tx)
	if err := upsertSetting(ctx, tx, settingKeyOAuth, oauth, true, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *SetupRepository) get(ctx context.Context, key string) (*ent.SystemSetting, bool, error) {
	record, err := r.client.SystemSetting.Query().Where(systemsetting.KeyEQ(key)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return record, true, nil
}

func upsertSetting(ctx context.Context, tx *ent.Tx, key string, value any, sensitive bool, now time.Time) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	existing, err := tx.SystemSetting.Query().Where(systemsetting.KeyEQ(key)).Only(ctx)
	if ent.IsNotFound(err) {
		_, err = tx.SystemSetting.Create().
			SetKey(key).
			SetValue(string(payload)).
			SetSensitive(sensitive).
			SetCreatedAt(now).
			SetUpdatedAt(now).
			Save(ctx)
		return err
	}
	if err != nil {
		return err
	}
	_, err = tx.SystemSetting.UpdateOne(existing).
		SetValue(string(payload)).
		SetSensitive(sensitive).
		SetUpdatedAt(now).
		Save(ctx)
	return err
}

type installationRecord struct {
	ProductName   string    `json:"product_name"`
	DefaultLocale string    `json:"default_locale"`
	CompletedAt   time.Time `json:"completed_at"`
}
