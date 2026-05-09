package httpadapter_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	httpadapter "aura.local/aura/apps/api/internal/adapter/http"
	"aura.local/aura/apps/api/internal/core/access"
	"aura.local/aura/apps/api/internal/platform/buildinfo"
	"aura.local/aura/apps/api/internal/platform/config"
	"aura.local/aura/apps/api/internal/platform/logging"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("access routes", func() {
	It("checks permissions through the access service", func() {
		accessService := &fakeAccessService{decision: access.Decision{Allowed: true}}
		app := httpadapter.New(httpadapter.Options{
			Build:  buildinfo.Info{Version: "test"},
			Config: testAccessConfig(),
			Logger: logging.New(config.LoggingConfig{Level: "disabled"}),
			Access: accessService,
		})

		resp, err := app.Test(jsonRequest(
			"POST",
			"/api/v1/access/check",
			`{"resource":{"type":"tenant","id":"tenant_1"},"permission":"manage","subject":{"object":{"type":"user","id":"user_1"}}}`,
		))

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(200))
		var body struct {
			Decision access.Decision `json:"decision"`
		}
		Expect(json.NewDecoder(resp.Body).Decode(&body)).To(Succeed())
		Expect(body.Decision.Allowed).To(BeTrue())
		Expect(accessService.checked.Permission).To(Equal("manage"))
	})

	It("grants relationships through the access service", func() {
		accessService := &fakeAccessService{}
		app := httpadapter.New(httpadapter.Options{
			Build:  buildinfo.Info{Version: "test"},
			Config: testAccessConfig(),
			Logger: logging.New(config.LoggingConfig{Level: "disabled"}),
			Access: accessService,
		})

		resp, err := app.Test(jsonRequest(
			"POST",
			"/api/v1/access/relationships/grant",
			`{"relationships":[{"resource":{"type":"tenant","id":"tenant_1"},"relation":"owner","subject":{"object":{"type":"user","id":"user_1"}}}]}`,
		))

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(200))
		Expect(accessService.granted).To(HaveLen(1))
		Expect(accessService.granted[0].Relation).To(Equal("owner"))
	})

	It("returns stable access error codes", func() {
		accessService := &fakeAccessService{err: access.ErrStoreUnavailable}
		app := httpadapter.New(httpadapter.Options{
			Build:  buildinfo.Info{Version: "test"},
			Config: testAccessConfig(),
			Logger: logging.New(config.LoggingConfig{Level: "disabled"}),
			Access: accessService,
		})

		resp, err := app.Test(jsonRequest(
			"POST",
			"/api/v1/access/check",
			`{"resource":{"type":"tenant","id":"tenant_1"},"permission":"manage","subject":{"object":{"type":"user","id":"user_1"}}}`,
		))

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(503))
		var body struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		Expect(json.NewDecoder(resp.Body).Decode(&body)).To(Succeed())
		Expect(body.Error.Code).To(Equal("access_store_unavailable"))
	})

	It("does not register access routes when the service is absent", func() {
		app := httpadapter.New(httpadapter.Options{
			Build:  buildinfo.Info{Version: "test"},
			Config: testAccessConfig(),
			Logger: logging.New(config.LoggingConfig{Level: "disabled"}),
		})

		resp, err := app.Test(httptest.NewRequest("POST", "/api/v1/access/check", nil))

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(404))
	})

	It("keeps access routes disabled unless the local development API is enabled", func() {
		app := httpadapter.New(httpadapter.Options{
			Build:  buildinfo.Info{Version: "test"},
			Config: testConfig(),
			Logger: logging.New(config.LoggingConfig{Level: "disabled"}),
			Access: &fakeAccessService{decision: access.Decision{Allowed: true}},
		})

		resp, err := app.Test(jsonRequest(
			"POST",
			"/api/v1/access/check",
			`{"resource":{"type":"tenant","id":"tenant_1"},"permission":"manage","subject":{"object":{"type":"user","id":"user_1"}}}`,
		))

		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(404))
	})
})

type fakeAccessService struct {
	granted  []access.Relationship
	revoked  []access.Relationship
	checked  access.CheckRequest
	decision access.Decision
	err      error
}

func jsonRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func testAccessConfig() config.Config {
	cfg := testConfig()
	cfg.Permission.DevHTTPAPIEnabled = true
	return cfg
}

func (f *fakeAccessService) BootstrapSchema(ctx context.Context) error {
	return f.err
}

func (f *fakeAccessService) Grant(ctx context.Context, relationships []access.Relationship) error {
	if f.err != nil {
		return f.err
	}
	f.granted = relationships
	return nil
}

func (f *fakeAccessService) Revoke(ctx context.Context, relationships []access.Relationship) error {
	if f.err != nil {
		return f.err
	}
	f.revoked = relationships
	return nil
}

func (f *fakeAccessService) Check(ctx context.Context, request access.CheckRequest) (access.Decision, error) {
	if f.err != nil {
		return access.Decision{}, f.err
	}
	f.checked = request
	return f.decision, nil
}
