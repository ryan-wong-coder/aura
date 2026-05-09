export type SystemInfo = {
  build: {
    version: string;
    commit: string;
    built_at: string;
  };
  locales: Array<"zh-CN" | "en-US">;
  realtime: {
    enabled: boolean;
  };
};

export type AuthSession = {
  id: string;
  user_id: string;
  tenant_id: string;
  email: string;
  name: string;
  role: string;
  expires_at: string;
};

export type AuthResponse = {
  access_token: string;
  expires_at: string;
  session: AuthSession;
};

export type SetupSMTP = {
  host: string;
  port: number;
  username?: string;
  password?: string;
  from: string;
  start_tls: boolean;
};

export type PublicSetupSMTP = Omit<SetupSMTP, "password"> & {
  configured: boolean;
  password_set: boolean;
};

export type SetupOAuth = {
  enabled: boolean;
  name: string;
  client_id: string;
  client_secret?: string;
  auth_url: string;
  token_url: string;
  userinfo_url: string;
  redirect_url: string;
  scopes: string[];
};

export type PublicSetupOAuth = Omit<SetupOAuth, "client_secret"> & {
  configured: boolean;
  client_secret_set: boolean;
};

export type SetupStatus = {
  initialized: boolean;
  completed_at?: string;
  installation: {
    product_name: string;
    default_locale: "zh-CN" | "en-US";
  };
  smtp: PublicSetupSMTP;
  oauth: PublicSetupOAuth;
  required_steps: string[];
  steps: Array<{
    key: string;
    status: "done" | "current" | "pending";
  }>;
};

export type AuraClientOptions = {
  baseUrl: string;
  fetcher?: typeof fetch;
};

export function createAuraClient({ baseUrl, fetcher = fetch }: AuraClientOptions) {
  async function request<T>(path: string, init?: RequestInit): Promise<T> {
    const response = await fetcher(`${baseUrl}${path}`, {
      credentials: "include",
      headers: {
        "Content-Type": "application/json",
        ...init?.headers,
      },
      ...init,
    });
    if (!response.ok) {
      let code = `http_${response.status}`;
      try {
        const body = (await response.json()) as { error?: { code?: string } };
        code = body.error?.code ?? code;
      } catch {
        // Keep the stable HTTP fallback if the response is not JSON.
      }
      throw new AuraApiError(code, response.status);
    }
    return response.json() as Promise<T>;
  }

  return {
    async getSystemInfo(): Promise<SystemInfo> {
      return request<SystemInfo>("/system/info");
    },
    async requestEmailCode(input: { email: string; purpose: "register" | "login"; locale: string }) {
      return request<{ status: string }>("/auth/email-code/request", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },
    async register(input: { email: string; code: string; password: string; name: string; tenant_name: string }) {
      return request<AuthResponse>("/auth/register", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },
    async loginPassword(input: { email: string; password: string }) {
      return request<AuthResponse>("/auth/login/password", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },
    async loginEmailCode(input: { email: string; code: string }) {
      return request<AuthResponse>("/auth/login/email-code", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },
    async refresh() {
      return request<AuthResponse>("/auth/refresh", { method: "POST" });
    },
    async logout() {
      return request<{ status: string }>("/auth/logout", { method: "POST" });
    },
    async getSession(accessToken: string) {
      return request<{ session: AuthSession }>("/auth/session", {
        headers: { Authorization: `Bearer ${accessToken}` },
      });
    },
    oauthStartUrl(provider: string) {
      return `${baseUrl}/auth/oauth/${provider}/start`;
    },
    async getSetupStatus() {
      return request<SetupStatus>("/setup/status");
    },
    async testSetupEmail(input: { smtp: SetupSMTP; recipient: string; locale: string }) {
      return request<{ status: string }>("/setup/email/test", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },
    async completeSetup(input: {
      product_name: string;
      default_locale: "zh-CN" | "en-US";
      smtp: SetupSMTP;
      oauth?: SetupOAuth;
      test_email?: string;
      locale: string;
    }) {
      return request<SetupStatus>("/setup/complete", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },
    async saveSetupEmail(input: { smtp: SetupSMTP; test_email?: string; locale: string }) {
      return request<SetupStatus>("/setup/email", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },
    async saveSetupOAuth(input: { oauth: SetupOAuth }) {
      return request<SetupStatus>("/setup/oauth", {
        method: "POST",
        body: JSON.stringify(input),
      });
    },
  };
}

export class AuraApiError extends Error {
  readonly code: string;
  readonly status: number;

  constructor(code: string, status: number) {
    super(code);
    this.name = "AuraApiError";
    this.code = code;
    this.status = status;
  }
}
