import { Button } from "@heroui/react";
import { useEffect, useState } from "react";

import { useI18n } from "@/lib/i18n/i18n-provider";

export function CodeRequestButton({ disabled, onRequest }: { disabled?: boolean; onRequest: () => Promise<void> }) {
  const { t } = useI18n();
  const [remaining, setRemaining] = useState(0);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (remaining <= 0) {
      return;
    }
    const timer = window.setTimeout(() => setRemaining((value) => value - 1), 1000);
    return () => window.clearTimeout(timer);
  }, [remaining]);

  async function handlePress() {
    setLoading(true);
    try {
      await onRequest();
      setRemaining(60);
    } finally {
      setLoading(false);
    }
  }

  return (
    <Button isDisabled={disabled || remaining > 0 || loading} type="button" variant="secondary" onPress={handlePress}>
      {remaining > 0 ? t("auth.codeCountdown").replace("{seconds}", String(remaining)) : t("auth.sendCode")}
    </Button>
  );
}
