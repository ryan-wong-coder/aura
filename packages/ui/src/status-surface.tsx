import { Card, CardContent } from "@heroui/react";
import type { PropsWithChildren } from "react";

type StatusSurfaceProps = PropsWithChildren<{
  title: string;
}>;

export function StatusSurface({ title, children }: StatusSurfaceProps) {
  return (
    <Card>
      <CardContent>
        <strong>{title}</strong>
        {children}
      </CardContent>
    </Card>
  );
}
