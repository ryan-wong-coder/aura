import { Card, CardContent } from "@heroui/react";

import { RealtimeBadge } from "@/components/effects/realtime-badge";
import { SectionHeader } from "@/components/layout/section-header";
import { useI18n } from "@/lib/i18n/i18n-provider";

export function MessagePreview() {
  const { t, tList } = useI18n();
  const messages = tList("messages.items");

  return (
    <Card className="aura-panel" id="messages">
      <CardContent>
        <div className="aura-panel-heading">
          <SectionHeader title={t("messages.title")} description={t("messages.description")} />
          <RealtimeBadge />
        </div>
        <ul className="aura-list">
          {messages.map((message) => (
            <li key={message}>
              <span>{message}</span>
              <small>{t("messages.justNow")}</small>
            </li>
          ))}
        </ul>
      </CardContent>
    </Card>
  );
}
