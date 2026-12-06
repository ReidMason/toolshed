import { Files as FilesIcon } from "lucide-react";

import type { ToolManifest } from "@/lib/tool";
import { Files } from "@/tools/files/Files";

export const manifest: ToolManifest = {
  id: "files",
  name: "Files",
  description: "File storage (stub).",
  icon: FilesIcon,
  route: "/files",
  component: Files,
};
