import { createContext, useCallback, useContext, useEffect, useMemo, useState, type PropsWithChildren } from "react";

import { AuraApiError, createAuraClient, type SetupOAuth, type SetupSMTP, type SetupStatus } from "@aura/api-client";

type SetupState = "loading" | "ready" | "error";

type SetupContextValue = {
  state: SetupState;
  status: SetupStatus | null;
  errorCode: string | null;
  refresh: () => Promise<void>;
  testEmail: (input: { smtp: SetupSMTP; recipient: string; locale: string }) => Promise<void>;
  complete: (input: {
    productName: string;
    defaultLocale: "zh-CN" | "en-US";
    smtp: SetupSMTP;
    oauth?: SetupOAuth;
    testEmail?: string;
    locale: string;
  }) => Promise<void>;
  saveEmail: (input: { smtp: SetupSMTP; testEmail?: string; locale: string }) => Promise<void>;
  saveOAuth: (input: { oauth: SetupOAuth }) => Promise<void>;
  clearError: () => void;
};

const apiBaseUrl = import.meta.env.VITE_AURA_API_BASE_URL ?? "http://127.0.0.1:8080/api/v1";
const client = createAuraClient({ baseUrl: apiBaseUrl, fetcher: (...args) => fetch(...args) });
const SetupContext = createContext<SetupContextValue | null>(null);

export function SetupProvider({ children }: PropsWithChildren) {
  const [state, setState] = useState<SetupState>("loading");
  const [status, setStatus] = useState<SetupStatus | null>(null);
  const [errorCode, setErrorCode] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    setState("loading");
    try {
      setStatus(await client.getSetupStatus());
      setErrorCode(null);
      setState("ready");
    } catch (error) {
      setErrorCode(error instanceof AuraApiError ? error.code : "setup_unknown_error");
      setState("error");
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const value = useMemo<SetupContextValue>(
    () => ({
      state,
      status,
      errorCode,
      refresh,
      async testEmail(input) {
        try {
          await client.testSetupEmail(input);
          setErrorCode(null);
        } catch (error) {
          const code = error instanceof AuraApiError ? error.code : "setup_unknown_error";
          setErrorCode(code);
          throw error;
        }
      },
      async complete(input) {
        try {
          const nextStatus = await client.completeSetup({
            product_name: input.productName,
            default_locale: input.defaultLocale,
            smtp: input.smtp,
            oauth: input.oauth,
            test_email: input.testEmail,
            locale: input.locale,
          });
          setStatus(nextStatus);
          setErrorCode(null);
          setState("ready");
        } catch (error) {
          const code = error instanceof AuraApiError ? error.code : "setup_unknown_error";
          setErrorCode(code);
          throw error;
        }
      },
      async saveEmail(input) {
        try {
          const nextStatus = await client.saveSetupEmail({
            smtp: input.smtp,
            test_email: input.testEmail,
            locale: input.locale,
          });
          setStatus(nextStatus);
          setErrorCode(null);
          setState("ready");
        } catch (error) {
          const code = error instanceof AuraApiError ? error.code : "setup_unknown_error";
          setErrorCode(code);
          throw error;
        }
      },
      async saveOAuth(input) {
        try {
          const nextStatus = await client.saveSetupOAuth({ oauth: input.oauth });
          setStatus(nextStatus);
          setErrorCode(null);
          setState("ready");
        } catch (error) {
          const code = error instanceof AuraApiError ? error.code : "setup_unknown_error";
          setErrorCode(code);
          throw error;
        }
      },
      clearError() {
        setErrorCode(null);
      },
    }),
    [errorCode, refresh, state, status],
  );

  return <SetupContext.Provider value={value}>{children}</SetupContext.Provider>;
}

export function useSetup() {
  const value = useContext(SetupContext);
  if (!value) {
    throw new Error("useSetup must be used inside SetupProvider");
  }
  return value;
}
