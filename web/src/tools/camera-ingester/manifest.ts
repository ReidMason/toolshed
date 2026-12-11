import { Camera } from "lucide-react";

import type { ToolManifest } from "@/lib/tool";
import { CameraIngester } from "@/tools/camera-ingester/CameraIngester";

export const manifest: ToolManifest = {
  id: "camera-ingester",
  name: "Camera Ingester",
  description: "Import photos and videos from a camera's SD card.",
  icon: Camera,
  route: "/camera-ingester",
  component: CameraIngester,
};
