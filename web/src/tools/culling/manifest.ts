import { Images } from "lucide-react";

import type { ToolManifest } from "@/lib/tool";
import { Culling } from "@/tools/culling/Culling";

export const manifest: ToolManifest = {
  id: "culling",
  name: "Culling",
  description: "Group camera bursts and pick keepers.",
  icon: Images,
  route: "/culling",
  optional: true,
  component: Culling,
};
