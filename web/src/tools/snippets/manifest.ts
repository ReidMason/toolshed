import { ClipboardPaste } from "lucide-react";

import type { ToolManifest } from "@/lib/tool";
import { Snippets } from "@/tools/snippets/Snippets";

export const manifest: ToolManifest = {
  id: "snippets",
  name: "Snippets",
  description: "Save a Snippet and share it with a link.",
  icon: ClipboardPaste,
  route: "/snippets",
  component: Snippets,
};
