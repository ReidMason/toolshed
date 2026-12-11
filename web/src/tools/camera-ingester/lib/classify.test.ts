import { describe, expect, it } from "vitest";

import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";
import { classifyCardFile, splitCard } from "@/tools/camera-ingester/lib/classify";

describe("classifyCardFile", () => {
  it.each(["DCIM/A.ARW", "DCIM/a.jpg", "DCIM/A.HIF", "PRIVATE/M4ROOT/CLIP/C1.MP4", "C1.MOV", "PRIVATE/M4ROOT/CLIP/C1M01.XML"])("treats %s as Media", (path) => {
    expect(classifyCardFile(path, "")).toEqual({ media: true });
  });

  it("classifies an unknown extension by its listed MIME type", () => {
    expect(classifyCardFile("CLIP/C1.MXF", "video/mp4")).toEqual({ media: true });
  });

  it("ignores unknown extensions with an unlisted MIME type", () => {
    expect(classifyCardFile("CLIP/C1.MKV", "video/x-matroska")).toEqual({ media: false, reason: "unsupported" });
    expect(classifyCardFile("MISC/notes.txt", "text/plain")).toEqual({ media: false, reason: "unsupported" });
  });

  it("ignores thumbnail and proxy folders whatever the extension", () => {
    expect(classifyCardFile("PRIVATE/M4ROOT/THMBNL/C1T01.JPG", "image/jpeg")).toEqual({ media: false, reason: "thumbnail" });
    expect(classifyCardFile("PRIVATE/M4ROOT/SUB/C1S03.MP4", "video/mp4")).toEqual({ media: false, reason: "proxy" });
  });
});

describe("splitCard", () => {
  it("separates Media from ignored files with their reasons", () => {
    const card = (path: string): CardFile => ({ path, file: new File(["x"], path) });
    const { media, ignored } = splitCard([card("DCIM/A.ARW"), card("MISC/notes.txt"), card("PRIVATE/M4ROOT/SUB/S.MP4")]);
    expect(media.map((m) => m.path)).toEqual(["DCIM/A.ARW"]);
    expect(ignored).toEqual([
      { path: "MISC/notes.txt", reason: "unsupported" },
      { path: "PRIVATE/M4ROOT/SUB/S.MP4", reason: "proxy" },
    ]);
  });
});
