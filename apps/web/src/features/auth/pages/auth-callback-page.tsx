import { Spinner } from "@heroui/react";
import { useEffect } from "react";

import { AuthShell } from "@/features/auth/components/auth-shell";
import { useAuth } from "@/lib/auth/auth-provider";
import { navigate } from "@/lib/auth/route";
import { useI18n } from "@/lib/i18n/i18n-provider";

export function AuthCallbackPage() {
  const { t } = useI18n();
  const auth = useAuth();

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (params.get("status") !== "success") {
      navigate("/login");
      return;
    }
    void auth.refresh().then(() => navigate("/"));
  }, [auth]);

  return (
    <AuthShell title={t("auth.callback.title")} description={t("auth.callback.description")}>
      <div className="aura-auth-card aura-auth-loading">
        <Spinner />
      </div>
    </AuthShell>
  );
}
