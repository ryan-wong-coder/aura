import { Alert } from "@heroui/react";

import { useI18n } from "@/lib/i18n/i18n-provider";

export function AuthError({ code }: { code: string | null }) {
  const { t } = useI18n();
  if (!code) {
    return null;
  }
  return (
    <Alert status="danger">
      <Alert.Content>
        <Alert.Title>{t("auth.errorTitle")}</Alert.Title>
        <Alert.Description>{t(`auth.errors.${code}`)}</Alert.Description>
      </Alert.Content>
    </Alert>
  );
}
