import type { ComponentType, ReactElement } from "react";

export type ToolManifest = {
  id: string;
  name: string;
  description: string;
  icon: ComponentType<{ className?: string }>;
  route: string;
  /** Offered only when the server reports the backend Tool as mounted. */
  optional?: boolean;
  component: () => ReactElement;
};
