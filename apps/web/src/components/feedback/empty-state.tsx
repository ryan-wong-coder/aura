import { Button } from "@heroui/react";

type EmptyStateProps = {
  title: string;
  description: string;
  actionLabel: string;
};

export function EmptyState({ title, description, actionLabel }: EmptyStateProps) {
  return (
    <div className="aura-empty-state">
      <div className="aura-empty-state-mark" aria-hidden="true" />
      <h3>{title}</h3>
      <p>{description}</p>
      <Button size="sm" variant="primary">
        {actionLabel}
      </Button>
    </div>
  );
}
