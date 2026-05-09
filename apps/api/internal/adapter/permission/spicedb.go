// Package permission owns SpiceDB authorization-store integration.
package permission

import (
	"context"
	"crypto/tls"
	"fmt"
	"strings"

	"aura.local/aura/apps/api/internal/core/access"
	"aura.local/aura/apps/api/internal/platform/config"

	v1 "github.com/authzed/authzed-go/proto/authzed/api/v1"
	authzed "github.com/authzed/authzed-go/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// SpiceDBStore implements access.Store with Authzed's SpiceDB client.
type SpiceDBStore struct {
	client *authzed.Client
}

// NewSpiceDBStore creates a SpiceDB-backed permission store.
func NewSpiceDBStore(cfg config.PermissionConfig) (*SpiceDBStore, error) {
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return nil, fmt.Errorf("permission.endpoint is required")
	}
	if strings.TrimSpace(cfg.PresharedKey) == "" {
		return nil, fmt.Errorf("permission.preshared_key is required")
	}

	transportCredentials := credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12})
	if cfg.Insecure {
		transportCredentials = insecure.NewCredentials()
	}
	options := []grpc.DialOption{
		grpc.WithTransportCredentials(transportCredentials),
		grpc.WithPerRPCCredentials(bearerTokenCredentials{
			token:         cfg.PresharedKey,
			allowInsecure: cfg.Insecure,
		}),
	}
	client, err := authzed.NewClient(cfg.Endpoint, options...)
	if err != nil {
		return nil, fmt.Errorf("create spicedb client: %w", err)
	}
	return &SpiceDBStore{client: client}, nil
}

// Close closes the underlying SpiceDB client connection.
func (s *SpiceDBStore) Close() error {
	return s.client.Close()
}

// WriteSchema writes a SpiceDB schema.
func (s *SpiceDBStore) WriteSchema(ctx context.Context, schema string) error {
	_, err := s.client.WriteSchema(ctx, &v1.WriteSchemaRequest{Schema: schema})
	return err
}

// WriteRelationships creates or touches relationship grants.
func (s *SpiceDBStore) WriteRelationships(ctx context.Context, relationships []access.Relationship) error {
	return s.writeRelationships(ctx, v1.RelationshipUpdate_OPERATION_TOUCH, relationships)
}

// DeleteRelationships deletes relationship grants.
func (s *SpiceDBStore) DeleteRelationships(ctx context.Context, relationships []access.Relationship) error {
	return s.writeRelationships(ctx, v1.RelationshipUpdate_OPERATION_DELETE, relationships)
}

// Check checks a permission with fully consistent reads for correctness.
func (s *SpiceDBStore) Check(ctx context.Context, request access.CheckRequest) (access.Decision, error) {
	resp, err := s.client.CheckPermission(ctx, &v1.CheckPermissionRequest{
		Resource:   objectRef(request.Resource),
		Permission: request.Permission,
		Subject:    subjectRef(request.Subject),
		Consistency: &v1.Consistency{
			Requirement: &v1.Consistency_FullyConsistent{FullyConsistent: true},
		},
	})
	if err != nil {
		return access.Decision{}, err
	}
	return access.Decision{
		Allowed:     resp.Permissionship == v1.CheckPermissionResponse_PERMISSIONSHIP_HAS_PERMISSION,
		Conditional: resp.Permissionship == v1.CheckPermissionResponse_PERMISSIONSHIP_CONDITIONAL_PERMISSION,
	}, nil
}

func (s *SpiceDBStore) writeRelationships(ctx context.Context, op v1.RelationshipUpdate_Operation, relationships []access.Relationship) error {
	updates := make([]*v1.RelationshipUpdate, 0, len(relationships))
	for _, relationship := range relationships {
		updates = append(updates, &v1.RelationshipUpdate{
			Operation: op,
			Relationship: &v1.Relationship{
				Resource: objectRef(relationship.Resource),
				Relation: relationship.Relation,
				Subject:  subjectRef(relationship.Subject),
			},
		})
	}
	_, err := s.client.WriteRelationships(ctx, &v1.WriteRelationshipsRequest{Updates: updates})
	return err
}

func objectRef(object access.Object) *v1.ObjectReference {
	return &v1.ObjectReference{ObjectType: object.Type, ObjectId: object.ID}
}

func subjectRef(subject access.Subject) *v1.SubjectReference {
	ref := &v1.SubjectReference{Object: objectRef(subject.Object)}
	if subject.OptionalRelation != "" {
		ref.OptionalRelation = subject.OptionalRelation
	}
	return ref
}

type bearerTokenCredentials struct {
	token         string
	allowInsecure bool
}

func (c bearerTokenCredentials) GetRequestMetadata(ctx context.Context, uri ...string) (map[string]string, error) {
	return map[string]string{"authorization": "Bearer " + c.token}, nil
}

func (c bearerTokenCredentials) RequireTransportSecurity() bool {
	return !c.allowInsecure
}
