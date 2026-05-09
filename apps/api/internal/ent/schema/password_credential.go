package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// PasswordCredential stores a user's password hash.
type PasswordCredential struct {
	ent.Schema
}

// Fields of the PasswordCredential.
func (PasswordCredential) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").DefaultFunc(uuid.NewString).Immutable(),
		field.String("user_id").NotEmpty().Unique(),
		field.String("password_hash").Sensitive().NotEmpty(),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the PasswordCredential.
func (PasswordCredential) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).Ref("password_credentials").Field("user_id").Unique().Required(),
	}
}
