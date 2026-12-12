import { describe, expect, it } from "vitest";

import { clusterStatus, clusterStatusClass } from "@/tools/culling/lib/clusterStatus";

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

describe("clusterStatusClass", () => {
  it("colours Rejected, Done and Unreviewed differently", () => {
    const classes = [
      clusterStatusClass({ done: true, rejected: true }),
      clusterStatusClass({ done: true, rejected: false }),
      clusterStatusClass({ done: false, rejected: false }),
    ];
    expect(new Set(classes).size).toBe(3);
  });
});
