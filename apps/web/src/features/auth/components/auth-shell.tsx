import type { ReactNode } from "react";

import { LanguageToggle } from "@/components/ui/language-toggle";
import { useI18n } from "@/lib/i18n/i18n-provider";

export function AuthShell({ children, title, description }: { children: ReactNode; title: string; description: string }) {
  const { t } = useI18n();

  return (
    <main className="aura-auth-page">
      <header className="aura-auth-header" aria-label={t("navigation.primary")}>
        <a className="aura-logo" href="/">
          Aura
        </a>
        <LanguageToggle />
      </header>
      <section className="aura-auth-layout">
        <div className="aura-auth-copy">
          <p className="aura-auth-kicker">{t("auth.kicker")}</p>
          <h1>{title}</h1>
          <p>{description}</p>
          <div className="aura-auth-proof" aria-label={t("auth.proofLabel")}>
            <span>{t("auth.proof.sessions")}</span>
            <span>{t("auth.proof.tenant")}</span>
            <span>{t("auth.proof.audit")}</span>
          </div>
        </div>
        {children}
      </section>
    </main>
  );
}
