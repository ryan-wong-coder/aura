package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// OAuthIdentity stores an external OAuth/OIDC identity binding.
type OAuthIdentity struct {
	ent.Schema
}

// Fields of the OAuthIdentity.
func (OAuthIdentity) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").DefaultFunc(uuid.NewString).Immutable(),
		field.String("user_id").NotEmpty(),
		field.String("provider").NotEmpty(),
		field.String("subject").NotEmpty(),
		field.String("email").NotEmpty(),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the OAuthIdentity.
func (OAuthIdentity) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).Ref("oauth_identities").Field("user_id").Unique().Required(),
	}
}

// Indexes of the OAuthIdentity.
func (OAuthIdentity) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("provider", "subject").Unique(),
		index.Fields("email"),
	}
}
