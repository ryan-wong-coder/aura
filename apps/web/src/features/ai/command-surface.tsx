import { Button, TextArea } from "@heroui/react";

import { AmbientPanel } from "@/components/effects/ambient-panel";
import { SectionHeader } from "@/components/layout/section-header";
import { useI18n } from "@/lib/i18n/i18n-provider";

export function CommandSurface() {
  const { t } = useI18n();

  return (
    <AmbientPanel tone="violet">
      <SectionHeader title={t("ai.title")} description={t("ai.description")} />
      <TextArea
        aria-label={t("ai.promptLabel")}
        placeholder={t("ai.promptPlaceholder")}
        rows={4}
        variant="secondary"
      />
      <div className="aura-panel-actions">
        <Button variant="primary">
          {t("ai.run")}
        </Button>
        <Button variant="secondary">
          {t("ai.save")}
        </Button>
      </div>
    </AmbientPanel>
  );
}
