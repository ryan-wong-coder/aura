package httpadapter_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	httpadapter "aura.local/aura/apps/api/internal/adapter/http"
	"aura.local/aura/apps/api/internal/platform/buildinfo"
	"aura.local/aura/apps/api/internal/platform/config"
	"aura.local/aura/apps/api/internal/platform/logging"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestHTTPAdapter(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "HTTP Adapter Suite")
}

var _ = Describe("HTTP adapter", func() {
	It("reports health", func() {
		app := httpadapter.New(httpadapter.Options{
			Build: buildinfo.Info{Version: "test", Commit: "test", BuiltAt: "test"},
			Config: config.Config{
				Supported: config.SupportedConfig{Locales: []string{"zh-CN", "en-US"}},
			},
			Logger: logging.New(config.LoggingConfig{Level: "disabled"}),
		})

		resp, err := app.Test(httptest.NewRequest("GET", "/healthz", nil))
		Expect(err).NotTo(HaveOccurred())
		Expect(resp.StatusCode).To(Equal(200))
	})

	It("exposes stable locale support", func() {
		app := httpadapter.New(httpadapter.Options{
			Build: buildinfo.Info{Version: "test", Commit: "test", BuiltAt: "test"},
			Config: config.Config{
				Supported: config.SupportedConfig{Locales: []string{"zh-CN", "en-US"}},
			},
			Logger: logging.New(config.LoggingConfig{Level: "disabled"}),
		})

		resp, err := app.Test(httptest.NewRequest("GET", "/api/v1/system/info", nil))
		Expect(err).NotTo(HaveOccurred())
		defer resp.Body.Close()

		var body map[string]any
		Expect(json.NewDecoder(resp.Body).Decode(&body)).To(Succeed())
		Expect(body).To(HaveKey("locales"))
	})
})
