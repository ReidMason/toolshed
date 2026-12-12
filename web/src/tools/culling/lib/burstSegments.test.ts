import { describe, expect, it } from "vitest";

import { burstSegments } from "@/tools/culling/lib/burstSegments";

describe("burstSegments", () => {
  it("is empty without Photos", () => {
    expect(burstSegments([])).toEqual([]);
  });
  it("keeps one segment for a single Burst", () => {
    expect(burstSegments([{ burst: 0 }, { burst: 0 }])).toEqual([{ burst: 0, photos: [{ burst: 0 }, { burst: 0 }] }]);
  });
  it("starts a new segment whenever the Burst changes", () => {
    expect(burstSegments([{ burst: 0 }, { burst: 1 }, { burst: 1 }]).map((s) => [s.burst, s.photos.length])).toEqual([
      [0, 1],
      [1, 2],
    ]);
  });
});
