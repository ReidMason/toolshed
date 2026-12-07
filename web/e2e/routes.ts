import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

const toolsDir = join(import.meta.dirname, "../src/tools");

function toolRoutes(): string[] {
  return readdirSync(toolsDir, { withFileTypes: true })
    .filter((entry) => entry.isDirectory())
    .map((entry) => readFileSync(join(toolsDir, entry.name, "manifest.ts"), "utf8").match(/route:\s*"([^"]+)"/)?.[1])
    .filter((route): route is string => route !== undefined);
}

export const routes = ["/", ...toolRoutes(), "/no-such-page"];
