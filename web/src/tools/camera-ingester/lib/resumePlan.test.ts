import { describe, expect, it } from "vitest";

import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";
import { pendingFiles } from "@/tools/camera-ingester/lib/resumePlan";

const card = (path: string, size: number): CardFile => ({ path, file: new File([new Uint8Array(size)], path) });

describe("pendingFiles", () => {
  it("skips files already verified with the same size", () => {
    const files = [card("A.ARW", 5), card("B.ARW", 3)];
    expect(pendingFiles(files, [{ path: "A.ARW", size: 5 }]).map((f) => f.path)).toEqual(["B.ARW"]);
  });

  it("re-uploads a file whose size differs from the verified one", () => {
    expect(pendingFiles([card("A.ARW", 6)], [{ path: "A.ARW", size: 5 }])).toHaveLength(1);
  });

  it("keeps everything when nothing is verified", () => {
    expect(pendingFiles([card("A.ARW", 1)], [])).toHaveLength(1);
  });
});
