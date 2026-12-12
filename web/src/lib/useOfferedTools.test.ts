import { describe, expect, it } from "vitest";

import type { ToolManifest } from "@/lib/tool";
import { offeredTools } from "@/lib/useOfferedTools";

const tool = (id: string, optional?: boolean) => ({ id, optional }) as ToolManifest;

describe("offeredTools", () => {
  const all = [tool("files"), tool("culling", true)];

  it("hides optional tools until the server reports them mounted", () => {
    expect(offeredTools(all, undefined).map((t) => t.id)).toEqual(["files"]);
    expect(offeredTools(all, ["files"]).map((t) => t.id)).toEqual(["files"]);
  });

  it("offers optional tools the server mounts", () => {
    expect(offeredTools(all, ["files", "culling"]).map((t) => t.id)).toEqual(["files", "culling"]);
  });
});
