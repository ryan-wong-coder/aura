import { Button, Card, CardContent } from "@heroui/react";
import { useEffect, useState, type FormEvent } from "react";

import { AuthError } from "@/features/auth/components/auth-error";
import { AuthShell } from "@/features/auth/components/auth-shell";
import { CodeRequestButton } from "@/features/auth/components/code-request-button";
import { FormField } from "@/features/auth/components/form-field";
import { navigate } from "@/lib/auth/route";
import { useAuth } from "@/lib/auth/auth-provider";
import { useI18n } from "@/lib/i18n/i18n-provider";
import { useSetup } from "@/lib/setup/setup-provider";

const envOAuthProvider = import.meta.env.VITE_AURA_OAUTH_PROVIDER ?? "";

export function LoginPage() {
  const { t, locale } = useI18n();
  const auth = useAuth();
  const setup = useSetup();
  const [mode, setMode] = useState<"password" | "code">("password");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (auth.status === "authenticated") {
      navigate("/");
    }
  }, [auth.status]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setLoading(true);
    try {
      if (mode === "password") {
        await auth.loginPassword({ email, password });
      } else {
        await auth.loginEmailCode({ email, code });
      }
      navigate("/");
    } finally {
      setLoading(false);
    }
  }
  const oauthProvider = setup.status?.oauth.enabled ? setup.status.oauth.name : envOAuthProvider;

  return (
    <AuthShell title={t("auth.login.title")} description={t("auth.login.description")}>
      <Card className="aura-auth-card">
        <CardContent>
          <div className="aura-auth-tabs" role="tablist" aria-label={t("auth.login.mode")}>
            <button aria-selected={mode === "password"} type="button" onClick={() => setMode("password")}>
              {t("auth.login.passwordTab")}
            </button>
            <button aria-selected={mode === "code"} type="button" onClick={() => setMode("code")}>
              {t("auth.login.codeTab")}
            </button>
          </div>
          <AuthError code={auth.errorCode} />
          <form className="aura-auth-form" onSubmit={handleSubmit}>
            <FormField label={t("auth.email")}>
              <input autoComplete="email" name="email" required type="email" value={email} onChange={(event) => setEmail(event.target.value)} />
            </FormField>
            {mode === "password" ? (
              <FormField label={t("auth.password")}>
                <input autoComplete="current-password" name="password" required type="password" value={password} onChange={(event) => setPassword(event.target.value)} />
              </FormField>
            ) : (
              <div className="aura-code-row">
                <FormField label={t("auth.code")}>
                  <input inputMode="numeric" name="code" required value={code} onChange={(event) => setCode(event.target.value)} />
                </FormField>
                <CodeRequestButton disabled={!email} onRequest={() => auth.requestEmailCode({ email, purpose: "login", locale })} />
              </div>
            )}
            <Button fullWidth isDisabled={loading} type="submit" variant="primary">
              {t("auth.login.submit")}
            </Button>
          </form>
          {oauthProvider ? (
            <>
              <div className="aura-auth-divider">{t("auth.or")}</div>
              <Button fullWidth type="button" variant="outline" onPress={() => { window.location.href = auth.oauthStartUrl(oauthProvider); }}>
                {t("auth.oauth")}
              </Button>
            </>
          ) : null}
          <p className="aura-auth-switch">
            {t("auth.login.noAccount")} <a href="/register">{t("auth.register.link")}</a>
          </p>
        </CardContent>
      </Card>
    </AuthShell>
  );
}
