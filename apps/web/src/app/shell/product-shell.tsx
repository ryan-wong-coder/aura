import { Button } from "@heroui/react";
import type { PropsWithChildren } from "react";

import { LanguageToggle } from "@/components/ui/language-toggle";
import { useAuth } from "@/lib/auth/auth-provider";
import { useI18n } from "@/lib/i18n/i18n-provider";

export function ProductShell({ children }: PropsWithChildren) {
  const { t } = useI18n();
  const { session, logout } = useAuth();

  return (
    <main className="aura-shell">
      <header className="aura-header" aria-label={t("navigation.primary")}>
        <div>
          <p className="aura-logo">Aura</p>
          <p className="aura-header-subtitle">{t("app.subtitle")}</p>
        </div>
        <nav className="aura-nav" aria-label={t("navigation.sections")}>
          <a href="#workspace">{t("navigation.workspace")}</a>
          <a href="#messages">{t("navigation.messages")}</a>
          <a href="#documents">{t("navigation.documents")}</a>
          <a href="#workflow">{t("navigation.workflow")}</a>
        </nav>
        <div className="aura-header-actions">
          <LanguageToggle />
          {session ? <span className="aura-session-chip">{session.name}</span> : null}
          <Button variant="primary">
            {t("actions.newTask")}
          </Button>
          <Button variant="secondary" onPress={() => void logout()}>
            {t("auth.logout")}
          </Button>
        </div>
      </header>
      {children}
    </main>
  );
}
