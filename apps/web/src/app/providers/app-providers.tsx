import type { PropsWithChildren } from "react";

import { AuthProvider } from "@/lib/auth/auth-provider";
import { I18nProvider } from "@/lib/i18n/i18n-provider";
import { SetupProvider } from "@/lib/setup/setup-provider";

export function AppProviders({ children }: PropsWithChildren) {
  return (
    <I18nProvider>
      <SetupProvider>
        <AuthProvider>{children}</AuthProvider>
      </SetupProvider>
    </I18nProvider>
  );
}
