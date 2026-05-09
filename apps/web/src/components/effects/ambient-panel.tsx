import type { PropsWithChildren } from "react";

type AmbientPanelProps = PropsWithChildren<{
  tone?: "blue" | "green" | "violet";
}>;

export function AmbientPanel({ children, tone = "blue" }: AmbientPanelProps) {
  return <section className={`aura-ambient-panel aura-ambient-panel-${tone}`}>{children}</section>;
}
