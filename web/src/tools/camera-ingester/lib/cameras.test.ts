import { describe, expect, it } from "vitest";

import { firstPhoto, layoutSignature } from "@/tools/camera-ingester/lib/cameras";

const card = (...paths: string[]) => paths.map((path) => ({ file: new File(["x"], path), path }));

describe("layoutSignature", () => {
  it("is the sorted top two folder levels, ignoring file names and card numbering", () => {
    const files = card(
      "PRIVATE/M4ROOT/CLIP/C0001.MP4",
      "DCIM/101MSDCF/DSC00010.ARW",
      "DCIM/100MSDCF/DSC00001.ARW",
      "MISC/notes.txt",
      "AUTORUN.INF",
    );
    expect(layoutSignature(files)).toBe("DCIM/NNNMSDCF|MISC|PRIVATE/M4ROOT");
  });

  it("matches the same card regardless of picking order", () => {
    expect(layoutSignature(card("B/x/1.JPG", "A/y/2.JPG"))).toBe(layoutSignature(card("A/y/2.JPG", "B/x/1.JPG")));
  });
});

describe("firstPhoto", () => {
  it("finds a JPEG or raw file to read the serial from, skipping videos", () => {
    const files = card("PRIVATE/M4ROOT/CLIP/C0001.MP4", "DCIM/100MSDCF/DSC00001.ARW", "DCIM/100MSDCF/DSC00002.JPG");
    expect(firstPhoto(files)?.path).toBe("DCIM/100MSDCF/DSC00001.ARW");
  });

  it("is undefined when the card has no photos", () => {
    expect(firstPhoto(card("PRIVATE/M4ROOT/CLIP/C0001.MP4"))).toBeUndefined();
  });
});
