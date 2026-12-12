import { describe, expect, it } from "vitest";

import { firstUnreviewedNumber } from "@/tools/culling/lib/firstUnreviewed";

describe("firstUnreviewedNumber", () => {
  it("returns the lowest unreviewed Burst number", () => {
    expect(
      firstUnreviewedNumber([
        { number: 1, reviewed: true },
        { number: 2, reviewed: false },
        { number: 3, reviewed: false },
      ]),
    ).toBe(2);
  });

  it("falls back to the first Burst when all are reviewed", () => {
    expect(
      firstUnreviewedNumber([
        { number: 1, reviewed: true },
        { number: 2, reviewed: true },
      ]),
    ).toBe(1);
  });
});
