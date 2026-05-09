package security_test

import (
	"time"

	"aura.local/aura/apps/api/internal/adapter/security"
	"aura.local/aura/apps/api/internal/core/identity"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("TokenIssuer", func() {
	It("issues and validates access token claims", func() {
		now := time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC)
		issuer := security.NewTokenIssuer("aura-test", "secret")
		token, expiresAt, err := issuer.Issue(identity.AuthSubject{
			UserID: "user_1", TenantID: "tenant_1", Email: "owner@example.com", Role: "owner",
		}, "session_1", 15*time.Minute, now)
		Expect(err).NotTo(HaveOccurred())
		Expect(expiresAt).To(Equal(now.Add(15 * time.Minute)))

		claims, err := issuer.Validate(token)
		Expect(err).NotTo(HaveOccurred())
		Expect(claims.SessionID).To(Equal("session_1"))
		Expect(claims.TenantID).To(Equal("tenant_1"))
		Expect(claims.Role).To(Equal("owner"))
	})
})
