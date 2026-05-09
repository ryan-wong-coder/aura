import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, vi } from "vitest";

import { App } from "./App";
import { AppProviders } from "./app/providers/app-providers";

describe("Aura app shell", () => {
  beforeEach(() => {
    window.localStorage.clear();
    window.history.pushState({}, "", "/");
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("renders the localized login page when no session can be restored", async () => {
    mockRefresh(401);

    render(
      <AppProviders>
        <App />
      </AppProviders>,
    );

    expect(await screen.findByRole("heading", { name: "登录 Aura" })).toBeInTheDocument();
  });

  it("restores a session and can switch workspace language", async () => {
    const user = userEvent.setup();
    mockRefresh(200);

    render(
      <AppProviders>
        <App />
      </AppProviders>,
    );

    expect(await screen.findByRole("heading", { name: "把企业协作压缩到一个智能工作区" })).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: "English" }));

    expect(
      screen.getByRole("heading", {
        name: "Compress enterprise collaboration into one intelligent workspace",
      }),
    ).toBeInTheDocument();
  });
});

function mockRefresh(status: 200 | 401) {
  vi.spyOn(globalThis, "fetch").mockImplementation(async (input) => {
    const url = String(input);
    if (url.endsWith("/setup/status")) {
      return new Response(
        JSON.stringify({
          initialized: true,
          installation: { product_name: "Aura", default_locale: "zh-CN" },
          smtp: { configured: true, host: "127.0.0.1", port: 1025, from: "Aura <no-reply@aura.local>", start_tls: false, password_set: false },
          oauth: {
            configured: false,
            enabled: false,
            name: "enterprise-oidc",
            client_id: "",
            auth_url: "",
            token_url: "",
            userinfo_url: "",
            redirect_url: "",
            scopes: ["openid", "email", "profile"],
            client_secret_set: false,
          },
          required_steps: [],
          steps: [
            { key: "system", status: "done" },
            { key: "smtp", status: "done" },
          ],
        }),
        { status: 200, headers: { "Content-Type": "application/json" } },
      );
    }
    if (url.endsWith("/auth/refresh") && status === 200) {
      return new Response(
        JSON.stringify({
          access_token: "test-access",
          expires_at: new Date(Date.now() + 60_000).toISOString(),
          session: {
            id: "session_1",
            user_id: "user_1",
            tenant_id: "tenant_1",
            email: "owner@example.com",
            name: "Owner",
            role: "owner",
            expires_at: new Date(Date.now() + 86_400_000).toISOString(),
          },
        }),
        { status: 200, headers: { "Content-Type": "application/json" } },
      );
    }
    return new Response(JSON.stringify({ error: { code: "auth_session_unavailable" } }), {
      status: 401,
      headers: { "Content-Type": "application/json" },
    });
  });
}
