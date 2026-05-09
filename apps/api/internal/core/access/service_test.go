package access_test

import (
	"context"
	"errors"
	"testing"

	"aura.local/aura/apps/api/internal/core/access"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestAccessCore(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Access Core Suite")
}

var _ = Describe("access service", func() {
	var store *fakeStore
	var service *access.Service

	BeforeEach(func() {
		store = &fakeStore{}
		service = access.NewService(store)
	})

	It("bootstraps the default schema", func() {
		Expect(service.BootstrapSchema(context.Background())).To(Succeed())

		Expect(store.schema).To(Equal(access.DefaultSchema))
	})

	It("writes valid relationship grants", func() {
		relationships := []access.Relationship{tenantOwnerRelationship()}

		Expect(service.Grant(context.Background(), relationships)).To(Succeed())

		Expect(store.written).To(Equal(relationships))
	})

	It("deletes valid relationship grants", func() {
		relationships := []access.Relationship{tenantOwnerRelationship()}

		Expect(service.Revoke(context.Background(), relationships)).To(Succeed())

		Expect(store.deleted).To(Equal(relationships))
	})

	It("checks permission decisions", func() {
		store.decision = access.Decision{Allowed: true}
		request := tenantManageCheck()

		decision, err := service.Check(context.Background(), request)

		Expect(err).NotTo(HaveOccurred())
		Expect(decision.Allowed).To(BeTrue())
		Expect(store.checked).To(Equal(request))
	})

	DescribeTable("rejects malformed references",
		func(relationships []access.Relationship) {
			err := service.Grant(context.Background(), relationships)

			Expect(err).To(MatchError(ContainSubstring("access invalid reference")))
			Expect(errors.Is(err, access.ErrInvalidReference)).To(BeTrue())
			Expect(access.ErrorCode(err)).To(Equal("access_invalid_reference"))
			Expect(store.written).To(BeNil())
		},
		Entry("empty relationship list", nil),
		Entry("invalid resource type", []access.Relationship{{
			Resource: access.Object{Type: "Tenant", ID: "tenant_1"},
			Relation: "owner",
			Subject:  access.Subject{Object: access.Object{Type: "user", ID: "user_1"}},
		}}),
		Entry("unsafe resource id", []access.Relationship{{
			Resource: access.Object{Type: "tenant", ID: "tenant:1"},
			Relation: "owner",
			Subject:  access.Subject{Object: access.Object{Type: "user", ID: "user_1"}},
		}}),
		Entry("invalid relation name", []access.Relationship{{
			Resource: access.Object{Type: "tenant", ID: "tenant_1"},
			Relation: "owner-admin",
			Subject:  access.Subject{Object: access.Object{Type: "user", ID: "user_1"}},
		}}),
	)

	It("wraps store failures with a stable unavailable code", func() {
		store.err = errors.New("dial failed")

		err := service.Grant(context.Background(), []access.Relationship{tenantOwnerRelationship()})

		Expect(err).To(MatchError(ContainSubstring("access store unavailable")))
		Expect(errors.Is(err, access.ErrStoreUnavailable)).To(BeTrue())
		Expect(access.ErrorCode(err)).To(Equal("access_store_unavailable"))
	})
})

func tenantOwnerRelationship() access.Relationship {
	return access.Relationship{
		Resource: access.Object{Type: "tenant", ID: "tenant_1"},
		Relation: "owner",
		Subject:  access.Subject{Object: access.Object{Type: "user", ID: "user_1"}},
	}
}

func tenantManageCheck() access.CheckRequest {
	return access.CheckRequest{
		Resource:   access.Object{Type: "tenant", ID: "tenant_1"},
		Permission: "manage",
		Subject:    access.Subject{Object: access.Object{Type: "user", ID: "user_1"}},
	}
}

type fakeStore struct {
	schema   string
	written  []access.Relationship
	deleted  []access.Relationship
	checked  access.CheckRequest
	decision access.Decision
	err      error
}

func (f *fakeStore) WriteSchema(ctx context.Context, schema string) error {
	if f.err != nil {
		return f.err
	}
	f.schema = schema
	return nil
}

func (f *fakeStore) WriteRelationships(ctx context.Context, relationships []access.Relationship) error {
	if f.err != nil {
		return f.err
	}
	f.written = relationships
	return nil
}

func (f *fakeStore) DeleteRelationships(ctx context.Context, relationships []access.Relationship) error {
	if f.err != nil {
		return f.err
	}
	f.deleted = relationships
	return nil
}

func (f *fakeStore) Check(ctx context.Context, request access.CheckRequest) (access.Decision, error) {
	if f.err != nil {
		return access.Decision{}, f.err
	}
	f.checked = request
	return f.decision, nil
}
