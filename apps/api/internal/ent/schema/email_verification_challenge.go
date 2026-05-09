package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// EmailVerificationChallenge records verification-code issuance for auditability.
type EmailVerificationChallenge struct {
	ent.Schema
}

// Fields of the EmailVerificationChallenge.
func (EmailVerificationChallenge) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").DefaultFunc(uuid.NewString).Immutable(),
		field.String("email").NotEmpty(),
		field.String("purpose").NotEmpty(),
		field.String("code_hash").Sensitive().NotEmpty(),
		field.Time("expires_at"),
		field.Time("consumed_at").Optional().Nillable(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

// Indexes of the EmailVerificationChallenge.
func (EmailVerificationChallenge) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email", "purpose", "created_at"),
	}
}
