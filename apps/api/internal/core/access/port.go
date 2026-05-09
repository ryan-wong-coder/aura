package access

import "context"

// Store is the authorization database port.
type Store interface {
	WriteSchema(ctx context.Context, schema string) error
	WriteRelationships(ctx context.Context, relationships []Relationship) error
	DeleteRelationships(ctx context.Context, relationships []Relationship) error
	Check(ctx context.Context, request CheckRequest) (Decision, error)
}
