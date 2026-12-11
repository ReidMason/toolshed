import { describe, expect, it } from "vitest";

import { filePercent, overallPercent } from "@/tools/camera-ingester/lib/progress";

describe("filePercent", () => {
  it("is the loaded share of the file", () => {
    expect(filePercent({ size: 200, loaded: 50 })).toBe(25);
  });

  it("treats an empty file as complete once started", () => {
    expect(filePercent({ size: 0, loaded: 0 })).toBe(100);
  });
});

describe("overallPercent", () => {
  it("weights files by size", () => {
    expect(
      overallPercent([
        { size: 900, loaded: 900 },
        { size: 100, loaded: 0 },
      ]),
    ).toBe(90);
  });

  it("rounds down so it never shows 100 early", () => {
    expect(overallPercent([{ size: 1000, loaded: 999 }])).toBe(99);
  });

  it("is 0 with no files", () => {
    expect(overallPercent([])).toBe(0);
  });
});
