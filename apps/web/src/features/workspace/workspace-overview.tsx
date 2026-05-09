import { Button } from "@heroui/react";

import { RealtimeBadge } from "@/components/effects/realtime-badge";
import { useI18n } from "@/lib/i18n/i18n-provider";

export function WorkspaceOverview() {
  const { t, formatNumber } = useI18n();

  return (
    <section className="aura-hero" id="workspace">
      <div className="aura-hero-copy">
        <RealtimeBadge />
        <h1>{t("workspace.title")}</h1>
        <p>{t("workspace.description")}</p>
        <div className="aura-hero-actions">
          <Button size="lg" variant="primary">
            {t("workspace.primaryAction")}
          </Button>
          <Button size="lg" variant="secondary">
            {t("workspace.secondaryAction")}
          </Button>
        </div>
      </div>
      <div className="aura-hero-metrics" aria-label={t("workspace.metricsLabel")}>
        <Metric value={formatNumber(18)} label={t("workspace.metricWorkflows")} />
        <Metric value={formatNumber(42)} label={t("workspace.metricDocuments")} />
        <Metric value={formatNumber(9)} label={t("workspace.metricAgents")} />
      </div>
    </section>
  );
}

function Metric({ value, label }: { value: string; label: string }) {
  return (
    <div className="aura-metric">
      <strong>{value}</strong>
      <span>{label}</span>
    </div>
  );
}
