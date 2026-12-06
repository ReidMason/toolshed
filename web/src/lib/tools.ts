import type { ToolManifest } from "@/lib/tool";

const modules = import.meta.glob<{ manifest: ToolManifest }>("/src/tools/*/manifest.ts", { eager: true });

export const tools: ToolManifest[] = Object.values(modules)
  .map((module) => module.manifest)
  .sort((a, b) => a.name.localeCompare(b.name));
