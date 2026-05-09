package identity_test

import (
	"aura.local/aura/apps/api/internal/core/identity"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("identity policies", func() {
	It("normalizes emails for global uniqueness", func() {
		email, err := identity.NormalizeEmail(" Owner@Example.COM ")
		Expect(err).NotTo(HaveOccurred())
		Expect(email).To(Equal("owner@example.com"))
	})

	It("requires passwords to be long and mixed", func() {
		Expect(identity.ValidatePassword("short1")).To(MatchError(identity.ErrWeakPassword))
		Expect(identity.ValidatePassword("longbutwithoutdigit")).To(MatchError(identity.ErrWeakPassword))
		Expect(identity.ValidatePassword("Enterprise1")).To(Succeed())
	})

	It("compares hashed proofs without exposing raw codes", func() {
		hash := identity.HashProof("123456")
		Expect(hash).NotTo(Equal("123456"))
		Expect(identity.EqualProof(hash, identity.HashProof("123456"))).To(BeTrue())
		Expect(identity.EqualProof(hash, identity.HashProof("000000"))).To(BeFalse())
	})
})
