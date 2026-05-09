import { Card, CardContent } from "@heroui/react";

import { SectionHeader } from "@/components/layout/section-header";
import { useI18n } from "@/lib/i18n/i18n-provider";

export function DocumentLibraryPreview() {
  const { t, tList } = useI18n();
  const documents = tList("documents.items");

  return (
    <Card className="aura-panel">
      <CardContent>
        <SectionHeader title={t("documents.title")} description={t("documents.description")} />
        <ul className="aura-list">
          {documents.map((item) => (
            <li key={item}>
              <span>{item}</span>
              <small>{t("documents.updated")}</small>
            </li>
          ))}
        </ul>
      </CardContent>
    </Card>
  );
}
