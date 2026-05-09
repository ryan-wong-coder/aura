import { Button, Card, CardContent } from "@heroui/react";
import { useEffect, useState, type FormEvent } from "react";

import { AuthError } from "@/features/auth/components/auth-error";
import { AuthShell } from "@/features/auth/components/auth-shell";
import { CodeRequestButton } from "@/features/auth/components/code-request-button";
import { FormField } from "@/features/auth/components/form-field";
import { useAuth } from "@/lib/auth/auth-provider";
import { navigate } from "@/lib/auth/route";
import { useI18n } from "@/lib/i18n/i18n-provider";

export function RegisterPage() {
  const { t, locale } = useI18n();
  const auth = useAuth();
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [tenantName, setTenantName] = useState("");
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
      await auth.register({ email, code, password, name, tenantName });
      navigate("/");
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthShell title={t("auth.register.title")} description={t("auth.register.description")}>
      <Card className="aura-auth-card">
        <CardContent>
          <AuthError code={auth.errorCode} />
          <form className="aura-auth-form" onSubmit={handleSubmit}>
            <FormField label={t("auth.tenantName")}>
              <input autoComplete="organization" name="tenantName" required value={tenantName} onChange={(event) => setTenantName(event.target.value)} />
            </FormField>
            <FormField label={t("auth.name")}>
              <input autoComplete="name" name="name" required value={name} onChange={(event) => setName(event.target.value)} />
            </FormField>
            <FormField label={t("auth.email")}>
              <input autoComplete="email" name="email" required type="email" value={email} onChange={(event) => setEmail(event.target.value)} />
            </FormField>
            <div className="aura-code-row">
              <FormField label={t("auth.code")}>
                <input inputMode="numeric" name="code" required value={code} onChange={(event) => setCode(event.target.value)} />
              </FormField>
              <CodeRequestButton disabled={!email} onRequest={() => auth.requestEmailCode({ email, purpose: "register", locale })} />
            </div>
            <FormField label={t("auth.password")}>
              <input autoComplete="new-password" minLength={10} name="password" required type="password" value={password} onChange={(event) => setPassword(event.target.value)} />
            </FormField>
            <Button fullWidth isDisabled={loading} type="submit" variant="primary">
              {t("auth.register.submit")}
            </Button>
          </form>
          <p className="aura-auth-switch">
            {t("auth.register.hasAccount")} <a href="/login">{t("auth.login.link")}</a>
          </p>
        </CardContent>
      </Card>
    </AuthShell>
  );
}
