import { Button, ButtonGroup } from "@heroui/react";

import { supportedLocales, useI18n } from "@/lib/i18n/i18n-provider";
import type { Locale } from "@/lib/i18n/types";

const labels: Record<Locale, string> = {
  "zh-CN": "简体中文",
  "en-US": "English",
};

export function LanguageToggle() {
  const { locale, setLocale, t } = useI18n();

  return (
    <ButtonGroup aria-label={t("settings.language")} size="sm" variant="secondary">
      {supportedLocales.map((candidate) => (
        <Button
          key={candidate}
          variant={candidate === locale ? "primary" : "secondary"}
          onPress={() => setLocale(candidate)}
        >
          {labels[candidate]}
        </Button>
      ))}
    </ButtonGroup>
  );
}
