import { Alert, Button, Card, CardContent, Spinner } from "@heroui/react";
import { useEffect, useMemo, useState, type FormEvent } from "react";

import type { SetupOAuth, SetupSMTP } from "@aura/api-client";

import { FormField } from "@/features/auth/components/form-field";
import { LanguageToggle } from "@/components/ui/language-toggle";
import { navigate } from "@/lib/auth/route";
import { useI18n } from "@/lib/i18n/i18n-provider";
import { useSetup } from "@/lib/setup/setup-provider";

type SetupForm = {
  productName: string;
  defaultLocale: "zh-CN" | "en-US";
  host: string;
  port: string;
  username: string;
  password: string;
  from: string;
  startTLS: boolean;
  testRecipient: string;
  oauthEnabled: boolean;
  oauthName: string;
  oauthClientID: string;
  oauthClientSecret: string;
  oauthAuthURL: string;
  oauthTokenURL: string;
  oauthUserInfoURL: string;
  oauthRedirectURL: string;
  oauthScopes: string;
};

const initialForm: SetupForm = {
  productName: "Aura",
  defaultLocale: "zh-CN",
  host: "127.0.0.1",
  port: "1025",
  username: "",
  password: "",
  from: "Aura <no-reply@aura.local>",
  startTLS: false,
  testRecipient: "",
  oauthEnabled: false,
  oauthName: "enterprise-oidc",
  oauthClientID: "",
  oauthClientSecret: "",
  oauthAuthURL: "",
  oauthTokenURL: "",
  oauthUserInfoURL: "",
  oauthRedirectURL: "http://127.0.0.1:8080/api/v1/auth/oauth/enterprise-oidc/callback",
  oauthScopes: "openid email profile",
};

export function SetupPage() {
  const { t, locale } = useI18n();
  const setup = useSetup();
  const [form, setForm] = useState<SetupForm>(() => ({ ...initialForm, defaultLocale: locale }));
  const [saving, setSaving] = useState(false);
  const [testing, setTesting] = useState(false);
  const [testSent, setTestSent] = useState(false);

  useEffect(() => {
    if (setup.status) {
      setForm((current) => ({
        ...current,
        productName: setup.status?.installation.product_name || current.productName,
        defaultLocale: setup.status?.installation.default_locale || current.defaultLocale,
        host: setup.status?.smtp.host || current.host,
        port: setup.status?.smtp.port ? String(setup.status.smtp.port) : current.port,
        username: setup.status?.smtp.username || current.username,
        from: setup.status?.smtp.from || current.from,
        startTLS: setup.status?.smtp.start_tls ?? current.startTLS,
        oauthEnabled: setup.status?.oauth.enabled ?? current.oauthEnabled,
        oauthName: setup.status?.oauth.name || current.oauthName,
        oauthClientID: setup.status?.oauth.client_id || current.oauthClientID,
        oauthAuthURL: setup.status?.oauth.auth_url || current.oauthAuthURL,
        oauthTokenURL: setup.status?.oauth.token_url || current.oauthTokenURL,
        oauthUserInfoURL: setup.status?.oauth.userinfo_url || current.oauthUserInfoURL,
        oauthRedirectURL: setup.status?.oauth.redirect_url || current.oauthRedirectURL,
        oauthScopes: setup.status?.oauth.scopes?.length ? setup.status.oauth.scopes.join(" ") : current.oauthScopes,
      }));
    }
  }, [setup.status]);

  const smtp = useMemo<SetupSMTP>(
    () => ({
      host: form.host,
      port: Number(form.port),
      username: form.username,
      password: form.password,
      from: form.from,
      start_tls: form.startTLS,
    }),
    [form],
  );
  const oauth = useMemo<SetupOAuth>(
    () => ({
      enabled: form.oauthEnabled,
      name: form.oauthName,
      client_id: form.oauthClientID,
      client_secret: form.oauthClientSecret,
      auth_url: form.oauthAuthURL,
      token_url: form.oauthTokenURL,
      userinfo_url: form.oauthUserInfoURL,
      redirect_url: form.oauthRedirectURL,
      scopes: form.oauthScopes.split(/\s+/).map((scope) => scope.trim()).filter(Boolean),
    }),
    [form],
  );

  async function handleTest() {
    setTesting(true);
    setTestSent(false);
    try {
      await setup.testEmail({ smtp, recipient: form.testRecipient, locale });
      setTestSent(true);
    } finally {
      setTesting(false);
    }
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    try {
      if (setup.status?.initialized) {
        await setup.saveEmail({ smtp, locale });
        await setup.saveOAuth({ oauth });
      } else {
        await setup.complete({
          productName: form.productName,
          defaultLocale: form.defaultLocale,
          smtp,
          oauth,
          testEmail: "",
          locale,
        });
        navigate("/register");
      }
    } finally {
      setSaving(false);
    }
  }

  if (setup.state === "loading") {
    return (
      <main className="aura-setup-page">
        <div className="aura-auth-loading">
          <Spinner />
          <p>{t("setup.loading")}</p>
        </div>
      </main>
    );
  }

  return (
    <main className="aura-setup-page">
      <header className="aura-setup-header" aria-label={t("navigation.primary")}>
        <a className="aura-logo" href="/">
          Aura
        </a>
        <LanguageToggle />
      </header>

      <section className="aura-setup-layout">
        <aside className="aura-setup-rail" aria-label={t("setup.steps")}>
          <div>
            <h1>{t("setup.title")}</h1>
            <p>{t("setup.description")}</p>
          </div>
          <SetupStepList />
        </aside>

        <Card className="aura-setup-card">
          <CardContent>
            <form className="aura-setup-form" onSubmit={handleSubmit}>
                {setup.status?.initialized ? (
                  <Alert status="success">
                    <Alert.Content>
                      <Alert.Title>{t("setup.ready.title")}</Alert.Title>
                      <Alert.Description>{t("setup.ready.description")}</Alert.Description>
                    </Alert.Content>
                  </Alert>
                ) : null}
                <div className="aura-setup-section">
                  <div className="aura-section-header">
                    <h2>{t("setup.system.title")}</h2>
                    <p>{t("setup.system.description")}</p>
                  </div>
                  <div className="aura-setup-grid two">
                    <FormField label={t("setup.productName")}>
                      <input required value={form.productName} onChange={(event) => setForm({ ...form, productName: event.target.value })} />
                    </FormField>
                    <FormField label={t("setup.defaultLocale")}>
                      <select value={form.defaultLocale} onChange={(event) => setForm({ ...form, defaultLocale: event.target.value as SetupForm["defaultLocale"] })}>
                        <option value="zh-CN">{t("setup.locale.zhCN")}</option>
                        <option value="en-US">{t("setup.locale.enUS")}</option>
                      </select>
                    </FormField>
                  </div>
                </div>

                <div className="aura-setup-section">
                  <div className="aura-section-header">
                    <h2>{t("setup.email.title")}</h2>
                    <p>{t("setup.email.description")}</p>
                  </div>
                  <div className="aura-setup-grid two">
                    <FormField label={t("setup.smtp.host")}>
                      <input required value={form.host} onChange={(event) => setForm({ ...form, host: event.target.value })} />
                    </FormField>
                    <FormField label={t("setup.smtp.port")}>
                      <input inputMode="numeric" required value={form.port} onChange={(event) => setForm({ ...form, port: event.target.value })} />
                    </FormField>
                    <FormField label={t("setup.smtp.username")}>
                      <input autoComplete="username" value={form.username} onChange={(event) => setForm({ ...form, username: event.target.value })} />
                    </FormField>
                    <FormField label={t("setup.smtp.password")}>
                      <input autoComplete="new-password" type="password" value={form.password} onChange={(event) => setForm({ ...form, password: event.target.value })} />
                    </FormField>
                  </div>
                  <FormField label={t("setup.smtp.from")}>
                    <input required value={form.from} onChange={(event) => setForm({ ...form, from: event.target.value })} />
                  </FormField>
                  <label className="aura-setup-switch">
                    <input checked={form.startTLS} type="checkbox" onChange={(event) => setForm({ ...form, startTLS: event.target.checked })} />
                    <span>{t("setup.smtp.startTLS")}</span>
                  </label>
                </div>

                <div className="aura-setup-section">
                  <div className="aura-section-header">
                    <h2>{t("setup.oauth.title")}</h2>
                    <p>{t("setup.oauth.description")}</p>
                  </div>
                  <label className="aura-setup-switch">
                    <input checked={form.oauthEnabled} type="checkbox" onChange={(event) => setForm({ ...form, oauthEnabled: event.target.checked })} />
                    <span>{t("setup.oauth.enabled")}</span>
                  </label>
                  <div className="aura-setup-grid two">
                    <FormField label={t("setup.oauth.name")}>
                      <input required={form.oauthEnabled} value={form.oauthName} onChange={(event) => setForm({ ...form, oauthName: event.target.value })} />
                    </FormField>
                    <FormField label={t("setup.oauth.clientID")}>
                      <input required={form.oauthEnabled} value={form.oauthClientID} onChange={(event) => setForm({ ...form, oauthClientID: event.target.value })} />
                    </FormField>
                    <FormField label={t("setup.oauth.clientSecret")}>
                      <input autoComplete="new-password" type="password" value={form.oauthClientSecret} onChange={(event) => setForm({ ...form, oauthClientSecret: event.target.value })} />
                    </FormField>
                    <FormField label={t("setup.oauth.scopes")}>
                      <input value={form.oauthScopes} onChange={(event) => setForm({ ...form, oauthScopes: event.target.value })} />
                    </FormField>
                  </div>
                  <FormField label={t("setup.oauth.authURL")}>
                    <input required={form.oauthEnabled} value={form.oauthAuthURL} onChange={(event) => setForm({ ...form, oauthAuthURL: event.target.value })} />
                  </FormField>
                  <FormField label={t("setup.oauth.tokenURL")}>
                    <input required={form.oauthEnabled} value={form.oauthTokenURL} onChange={(event) => setForm({ ...form, oauthTokenURL: event.target.value })} />
                  </FormField>
                  <FormField label={t("setup.oauth.userInfoURL")}>
                    <input required={form.oauthEnabled} value={form.oauthUserInfoURL} onChange={(event) => setForm({ ...form, oauthUserInfoURL: event.target.value })} />
                  </FormField>
                  <FormField label={t("setup.oauth.redirectURL")}>
                    <input required={form.oauthEnabled} value={form.oauthRedirectURL} onChange={(event) => setForm({ ...form, oauthRedirectURL: event.target.value })} />
                  </FormField>
                </div>

                <div className="aura-setup-section">
                  <div className="aura-section-header">
                    <h2>{t("setup.test.title")}</h2>
                    <p>{t("setup.test.description")}</p>
                  </div>
                  <div className="aura-setup-test-row">
                    <FormField label={t("setup.test.recipient")}>
                      <input type="email" value={form.testRecipient} onChange={(event) => setForm({ ...form, testRecipient: event.target.value })} />
                    </FormField>
                    <Button isDisabled={!form.testRecipient || testing} type="button" variant="outline" onPress={handleTest}>
                      {testing ? t("setup.test.sending") : t("setup.test.send")}
                    </Button>
                  </div>
                  {testSent ? (
                    <Alert status="success">
                      <Alert.Content>
                        <Alert.Title>{t("setup.test.sent")}</Alert.Title>
                      </Alert.Content>
                    </Alert>
                  ) : null}
                  <SetupError code={setup.errorCode} />
                </div>

                <div className="aura-setup-actions">
                  <Button isDisabled={saving} type="submit" variant="primary">
                    {saving ? t("setup.saving") : setup.status?.initialized ? t("setup.saveRuntime") : t("setup.complete")}
                  </Button>
                  {setup.status?.initialized ? (
                    <Button type="button" variant="outline" onPress={() => navigate("/register")}>
                      {t("setup.ready.register")}
                    </Button>
                  ) : null}
                </div>
              </form>
          </CardContent>
        </Card>
      </section>
    </main>
  );
}

function SetupStepList() {
  const { t } = useI18n();
  const { status } = useSetup();
  const steps = status?.steps ?? [
    { key: "system", status: "current" },
    { key: "smtp", status: "current" },
    { key: "identity", status: "pending" },
    { key: "realtime", status: "pending" },
    { key: "ai", status: "pending" },
    { key: "storage", status: "pending" },
  ];

  return (
    <ol className="aura-setup-steps">
      {steps.map((step) => (
        <li key={step.key} data-status={step.status}>
          <span aria-hidden="true" />
          <strong>{t(`setup.step.${step.key}`)}</strong>
          <small>{t(`setup.stepStatus.${step.status}`)}</small>
        </li>
      ))}
    </ol>
  );
}

function SetupError({ code }: { code: string | null }) {
  const { t } = useI18n();
  if (!code) {
    return null;
  }
  return (
    <Alert status="danger">
      <Alert.Content>
        <Alert.Title>{t("setup.errorTitle")}</Alert.Title>
        <Alert.Description>{t(`setup.errors.${code}`)}</Alert.Description>
      </Alert.Content>
    </Alert>
  );
}
