import { describe, expect, it } from "vitest";

import { countsLabel } from "@/tools/camera-ingester/lib/summary";

describe("countsLabel", () => {
  it("lists counts largest first", () => {
    expect(countsLabel({ jpeg: 1, raw: 12, mp4: 3 })).toBe("12 raw · 3 mp4 · 1 jpeg");
  });

  it("is empty when there is nothing", () => {
    expect(countsLabel({})).toBe("");
  });
});
