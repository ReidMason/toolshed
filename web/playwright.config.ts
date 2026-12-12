import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { defineConfig, devices } from "@playwright/test";

const port = Number(process.env.E2E_PORT ?? 8099);
// Workers re-evaluate this config, so the directory is shared through the environment.
const dataDir = (process.env.E2E_DATA_DIR ??= mkdtempSync(join(tmpdir(), "toolshed-data-")));

export default defineConfig({
  testDir: "e2e",
  fullyParallel: true,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? "github" : "list",
  use: { baseURL: `http://localhost:${port}` },
  projects: [{ name: "chromium", use: { ...devices["Desktop Chrome"] } }],
  webServer: {
    command: "go run ../cmd/toolshed",
    url: `http://localhost:${port}/api/health`,
    reuseExistingServer: !process.env.CI,
    env: { LISTEN_ADDR: `:${port}`, DATABASE_URL: "", S3_ENDPOINT: "", DATA_DIR: dataDir },
  },
});
