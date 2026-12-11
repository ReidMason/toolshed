import { describe, expect, it } from "vitest";

import { type DropEntry, cardPath, collectDropped } from "@/tools/camera-ingester/lib/cardFiles";

const fileEntry = (name: string): DropEntry => ({
  isFile: true,
  isDirectory: false,
  name,
  file: (resolve) => resolve(new File(["x"], name)),
});

const dirEntry = (name: string, children: DropEntry[]): DropEntry => ({
  isFile: false,
  isDirectory: true,
  name,
  createReader: () => {
    let done = false;
    return {
      readEntries: (resolve) => {
        resolve(done ? [] : children);
        done = true;
      },
    };
  },
});

describe("cardPath", () => {
  it("drops the picked folder name so paths are relative to the card root", () => {
    expect(cardPath("SONY/DCIM/100MSDCF/A.ARW")).toBe("DCIM/100MSDCF/A.ARW");
  });

  it("keeps a bare file name", () => {
    expect(cardPath("A.ARW")).toBe("A.ARW");
  });
});

describe("collectDropped", () => {
  it("walks a dropped card folder into card-relative paths", async () => {
    const card = dirEntry("SONY", [dirEntry("DCIM", [fileEntry("A.ARW")]), fileEntry("root.XML")]);
    const files = await collectDropped([card]);
    expect(files.map((f) => f.path).sort()).toEqual(["DCIM/A.ARW", "root.XML"]);
  });
});
