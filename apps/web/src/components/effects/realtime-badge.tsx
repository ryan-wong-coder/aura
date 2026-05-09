import { Chip } from "@heroui/react";

import { useI18n } from "@/lib/i18n/i18n-provider";

export function RealtimeBadge() {
  const { t } = useI18n();

  return (
    <Chip className="aura-realtime-badge" color="success" size="sm" variant="soft">
      <span className="aura-realtime-dot" aria-hidden="true" />
      {t("status.realtime")}
    </Chip>
  );
}
