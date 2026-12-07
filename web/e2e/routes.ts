import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

const toolsDir = join(import.meta.dirname, "../src/tools");

function toolRoute(dir: string): string {
  const route = readFileSync(join(toolsDir, dir, "manifest.ts"), "utf8").match(/route:\s*"([^"]+)"/)?.[1];
  if (route === undefined) throw new Error(`No parseable route in src/tools/${dir}/manifest.ts`);
  return route;
}

function toolRoutes(): string[] {
  return readdirSync(toolsDir, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => toolRoute(entry.name));
}

export const routes = ["/", ...toolRoutes(), "/no-such-page"];
