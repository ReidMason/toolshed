import { describe, expect, it } from "vitest";

import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";
import { pendingFiles } from "@/tools/camera-ingester/lib/resumePlan";

const card = (path: string, size: number, modified = 1000): CardFile => ({
  path,
  file: new File([new Uint8Array(size)], path, { lastModified: modified }),
});

describe("pendingFiles", () => {
  it("skips files already verified with the same size and modified time", () => {
    const files = [card("A.ARW", 5), card("B.ARW", 3)];
    expect(pendingFiles(files, [{ path: "A.ARW", size: 5, modifiedAt: 1000 }]).map((f) => f.path)).toEqual(["B.ARW"]);
  });

  it("re-uploads a file whose size differs from the verified one", () => {
    expect(pendingFiles([card("A.ARW", 6)], [{ path: "A.ARW", size: 5, modifiedAt: 1000 }])).toHaveLength(1);
  });

  it("re-uploads a file with the same name and size but a different modified time, as from another card", () => {
    expect(pendingFiles([card("A.ARW", 5, 2000)], [{ path: "A.ARW", size: 5, modifiedAt: 1000 }])).toHaveLength(1);
  });

  it("keeps everything when nothing is verified", () => {
    expect(pendingFiles([card("A.ARW", 1)], [])).toHaveLength(1);
  });
});
