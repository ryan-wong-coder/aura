import { createContext, useCallback, useContext, useEffect, useMemo, useState, type PropsWithChildren } from "react";

import { AuraApiError, createAuraClient, type AuthResponse, type AuthSession } from "@aura/api-client";

type AuthStatus = "loading" | "authenticated" | "unauthenticated";

type AuthContextValue = {
  status: AuthStatus;
  session: AuthSession | null;
  accessToken: string | null;
  errorCode: string | null;
  requestEmailCode: (input: { email: string; purpose: "register" | "login"; locale: string }) => Promise<void>;
  register: (input: { email: string; code: string; password: string; name: string; tenantName: string }) => Promise<void>;
  loginPassword: (input: { email: string; password: string }) => Promise<void>;
  loginEmailCode: (input: { email: string; code: string }) => Promise<void>;
  refresh: () => Promise<void>;
  logout: () => Promise<void>;
  oauthStartUrl: (provider: string) => string;
  clearError: () => void;
};

const apiBaseUrl = import.meta.env.VITE_AURA_API_BASE_URL ?? "http://127.0.0.1:8080/api/v1";
const client = createAuraClient({ baseUrl: apiBaseUrl, fetcher: (...args) => fetch(...args) });

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: PropsWithChildren) {
  const [status, setStatus] = useState<AuthStatus>("loading");
  const [session, setSession] = useState<AuthSession | null>(null);
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [errorCode, setErrorCode] = useState<string | null>(null);

  const applyAuth = useCallback((result: AuthResponse) => {
    setAccessToken(result.access_token);
    setSession(result.session);
    setStatus("authenticated");
    setErrorCode(null);
  }, []);

  const capture = useCallback((error: unknown) => {
    const code = error instanceof AuraApiError ? error.code : "auth_unknown_error";
    setErrorCode(code);
    throw error;
  }, []);

  const refresh = useCallback(async () => {
    try {
      applyAuth(await client.refresh());
    } catch (error) {
      setAccessToken(null);
      setSession(null);
      setStatus("unauthenticated");
      if (error instanceof AuraApiError && error.status === 401) {
        return;
      }
      setErrorCode(error instanceof AuraApiError ? error.code : "auth_unknown_error");
    }
  }, [applyAuth]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const value = useMemo<AuthContextValue>(
    () => ({
      status,
      session,
      accessToken,
      errorCode,
      async requestEmailCode(input) {
        try {
          await client.requestEmailCode(input);
          setErrorCode(null);
        } catch (error) {
          capture(error);
        }
      },
      async register(input) {
        try {
          applyAuth(
            await client.register({
              email: input.email,
              code: input.code,
              password: input.password,
              name: input.name,
              tenant_name: input.tenantName,
            }),
          );
        } catch (error) {
          capture(error);
        }
      },
      async loginPassword(input) {
        try {
          applyAuth(await client.loginPassword(input));
        } catch (error) {
          capture(error);
        }
      },
      async loginEmailCode(input) {
        try {
          applyAuth(await client.loginEmailCode(input));
        } catch (error) {
          capture(error);
        }
      },
      refresh,
      async logout() {
        try {
          await client.logout();
        } finally {
          setAccessToken(null);
          setSession(null);
          setStatus("unauthenticated");
        }
      },
      oauthStartUrl(provider) {
        return client.oauthStartUrl(provider);
      },
      clearError() {
        setErrorCode(null);
      },
    }),
    [accessToken, applyAuth, capture, errorCode, refresh, session, status],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const value = useContext(AuthContext);
  if (!value) {
    throw new Error("useAuth must be used inside AuthProvider");
  }
  return value;
}
