package access

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

// Service owns permission use cases without depending on SpiceDB directly.
type Service struct {
	store Store
}

// NewService creates an access service.
func NewService(store Store) *Service {
	return &Service{store: store}
}

// BootstrapSchema writes the default Aura permissions schema.
func (s *Service) BootstrapSchema(ctx context.Context) error {
	if err := s.store.WriteSchema(ctx, DefaultSchema); err != nil {
		return wrapStore(err)
	}
	return nil
}

// Grant creates relationship grants.
func (s *Service) Grant(ctx context.Context, relationships []Relationship) error {
	if err := validateRelationships(relationships); err != nil {
		return err
	}
	if err := s.store.WriteRelationships(ctx, relationships); err != nil {
		return wrapStore(err)
	}
	return nil
}

// Revoke deletes relationship grants.
func (s *Service) Revoke(ctx context.Context, relationships []Relationship) error {
	if err := validateRelationships(relationships); err != nil {
		return err
	}
	if err := s.store.DeleteRelationships(ctx, relationships); err != nil {
		return wrapStore(err)
	}
	return nil
}

// Check answers whether a subject has a permission.
func (s *Service) Check(ctx context.Context, request CheckRequest) (Decision, error) {
	if err := validateCheck(request); err != nil {
		return Decision{}, err
	}
	decision, err := s.store.Check(ctx, request)
	if err != nil {
		return Decision{}, wrapStore(err)
	}
	return decision, nil
}

func validateRelationships(relationships []Relationship) error {
	if len(relationships) == 0 {
		return invalidReference("relationships")
	}
	for _, relationship := range relationships {
		if err := validateObject(relationship.Resource, "resource"); err != nil {
			return err
		}
		if err := validateName(relationship.Relation, "relation"); err != nil {
			return err
		}
		if err := validateSubject(relationship.Subject); err != nil {
			return err
		}
	}
	return nil
}

func validateCheck(request CheckRequest) error {
	if err := validateObject(request.Resource, "resource"); err != nil {
		return err
	}
	if err := validateName(request.Permission, "permission"); err != nil {
		return err
	}
	return validateSubject(request.Subject)
}

func validateSubject(subject Subject) error {
	if err := validateObject(subject.Object, "subject"); err != nil {
		return err
	}
	if subject.OptionalRelation != "" {
		return validateName(subject.OptionalRelation, "subject relation")
	}
	return nil
}

func validateObject(object Object, label string) error {
	if err := validateName(object.Type, label+" type"); err != nil {
		return err
	}
	if strings.TrimSpace(object.ID) == "" {
		return invalidReference(label + " id")
	}
	if strings.ContainsAny(object.ID, "#:") {
		return invalidReference(label + " id")
	}
	return nil
}

func validateName(value, label string) error {
	if !namePattern.MatchString(strings.TrimSpace(value)) {
		return invalidReference(label)
	}
	return nil
}

func wrapStore(err error) error {
	return fmt.Errorf("%w: %v", ErrStoreUnavailable, err)
}
