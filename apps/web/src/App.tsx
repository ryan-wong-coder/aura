import { Spinner } from "@heroui/react";
import { useEffect } from "react";

import { ProductShell } from "./app/shell/product-shell";
import { CommandSurface } from "./features/ai/command-surface";
import { AuthCallbackPage } from "./features/auth/pages/auth-callback-page";
import { LoginPage } from "./features/auth/pages/login-page";
import { RegisterPage } from "./features/auth/pages/register-page";
import { DocumentLibraryPreview } from "./features/document/document-library-preview";
import { MeetingBrief } from "./features/meeting/meeting-brief";
import { MessagePreview } from "./features/messaging/message-preview";
import { SetupPage } from "./features/setup/pages/setup-page";
import { WorkspaceOverview } from "./features/workspace/workspace-overview";
import { useAuth } from "./lib/auth/auth-provider";
import { navigate, useRoute } from "./lib/auth/route";
import { useI18n } from "./lib/i18n/i18n-provider";
import { useSetup } from "./lib/setup/setup-provider";

export function App() {
  const route = useRoute();

  if (route.startsWith("/setup")) {
    return <SetupPage />;
  }

  return <SetupGate route={route} />;
}

function SetupGate({ route }: { route: string }) {
  const setup = useSetup();
  const { t } = useI18n();

  useEffect(() => {
    if (setup.state === "ready" && setup.status && !setup.status.initialized) {
      navigate("/setup");
    }
  }, [setup.state, setup.status]);

  if (setup.state === "loading") {
    return (
      <main className="aura-auth-page">
        <div className="aura-auth-loading">
          <Spinner />
          <p>{t("setup.loading")}</p>
        </div>
      </main>
    );
  }

  if (setup.state === "ready" && setup.status && !setup.status.initialized) {
    return null;
  }

  if (route.startsWith("/register")) {
    return <RegisterPage />;
  }
  if (route.startsWith("/auth/callback")) {
    return <AuthCallbackPage />;
  }
  if (route.startsWith("/login")) {
    return <LoginPage />;
  }

  return <ProtectedWorkspace />;
}

function ProtectedWorkspace() {
  const { status } = useAuth();
  const { t } = useI18n();

  useEffect(() => {
    if (status === "unauthenticated") {
      navigate("/login");
    }
  }, [status]);

  if (status === "loading") {
    return (
      <main className="aura-auth-page">
        <div className="aura-auth-loading">
          <Spinner />
          <p>{t("auth.loading")}</p>
        </div>
      </main>
    );
  }

  if (status !== "authenticated") {
    return null;
  }

  return (
    <ProductShell>
      <WorkspaceOverview />
      <div className="aura-dashboard-grid">
        <CommandSurface />
        <MessagePreview />
        <DocumentLibraryPreview />
        <MeetingBrief />
      </div>
    </ProductShell>
  );
}
