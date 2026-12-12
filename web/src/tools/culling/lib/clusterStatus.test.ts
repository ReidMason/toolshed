import { describe, expect, it } from "vitest";

import { clusterStatus } from "@/tools/culling/lib/clusterStatus";

describe("clusterStatus", () => {
  it("is Unreviewed until the Cluster is Done", () => {
    expect(clusterStatus({ done: false, rejected: false })).toBe("Unreviewed");
  });
  it("is Done once reviewed with Picks", () => {
    expect(clusterStatus({ done: true, rejected: false })).toBe("Done");
  });
  it("is Rejected when Done with no Picks", () => {
    expect(clusterStatus({ done: true, rejected: true })).toBe("Rejected");
  });
});
