import { Percent } from "lucide-react";

import { PercentageCalculator } from "@/tools/percentage-calculator/PercentageCalculator";
import type { ToolManifest } from "@/lib/tool";

export const manifest: ToolManifest = {
  id: "percentage-calculator",
  name: "Percentage Calculator",
  description: "Percentages of values, ratios and changes.",
  icon: Percent,
  route: "/percentage-calculator",
  component: PercentageCalculator,
};
