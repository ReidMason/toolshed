import { describe, expect, it } from "vitest";

import { scanSummary } from "@/tools/culling/lib/scanSummary";

describe("scanSummary", () => {
  it("lists new and unchanged Photos and omits zero changed and removed", () => {
    expect(scanSummary({ added: 3, changed: 0, unchanged: 5, removed: 0, unreadable: [] })).toBe(
      "Scan complete: 3 new, 5 unchanged.",
    );
  });

  it("includes changed, removed and unreadable counts when present", () => {
    expect(
      scanSummary({ added: 0, changed: 1, unchanged: 2, removed: 4, unreadable: [{ path: "a.ARW", error: "x" }] }),
    ).toBe("Scan complete: 0 new, 1 changed, 4 removed, 2 unchanged, 1 unreadable file.");
  });
});
