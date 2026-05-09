import { Card, CardContent, Chip } from "@heroui/react";

import { SectionHeader } from "@/components/layout/section-header";
import { useI18n } from "@/lib/i18n/i18n-provider";

export function MeetingBrief() {
  const { t, formatTime } = useI18n();

  return (
    <Card className="aura-panel">
      <CardContent>
        <SectionHeader title={t("meetings.title")} description={t("meetings.description")} />
        <div className="aura-meeting-card">
          <strong>{t("meetings.nextTitle")}</strong>
          <span>{formatTime(new Date("2026-05-08T18:30:00+08:00"))}</span>
          <Chip color="accent" size="sm" variant="soft">
            {t("meetings.aiMinutes")}
          </Chip>
        </div>
      </CardContent>
    </Card>
  );
}
