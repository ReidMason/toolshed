import type { ComponentType, ReactElement } from "react";

export type ToolManifest = {
  id: string;
  name: string;
  description: string;
  icon: ComponentType<{ className?: string }>;
  route: string;
  component: () => ReactElement;
};
