import { describe, expect, it } from "vitest";

import { type DropEntry, collectDropped, duplicatePaths, pickedPath } from "@/tools/files/lib/paths";

const fileEntry = (name: string): DropEntry => ({
  isFile: true,
  isDirectory: false,
  name,
  file: (resolve) => resolve(new File(["x"], name)),
});

const dirEntry = (name: string, children: DropEntry[], batchSize = 100): DropEntry => ({
  isFile: false,
  isDirectory: true,
  name,
  createReader: () => {
    let remaining = [...children];
    return {
      readEntries: (resolve) => {
        resolve(remaining.slice(0, batchSize));
        remaining = remaining.slice(batchSize);
      },
    };
  },
});

describe("collectDropped", () => {
  it("keeps bare filenames for flat drops", async () => {
    const result = await collectDropped([fileEntry("a.txt"), fileEntry("b.txt")]);
    expect(result.map((f) => f.path)).toEqual(["a.txt", "b.txt"]);
  });

  it("prefixes files with their directory path", async () => {
    const tree = dirEntry("proj", [fileEntry("readme.md"), dirEntry("src", [fileEntry("main.go")])]);
    const result = await collectDropped([tree, fileEntry("loose.txt")]);
    expect(result.map((f) => f.path)).toEqual(["proj/readme.md", "proj/src/main.go", "loose.txt"]);
  });

  it("reads directories that return entries in several batches", async () => {
    const tree = dirEntry("d", [fileEntry("1"), fileEntry("2"), fileEntry("3")], 2);
    const result = await collectDropped([tree]);
    expect(result.map((f) => f.path)).toEqual(["d/1", "d/2", "d/3"]);
  });
});

describe("pickedPath", () => {
  it("uses the relative path from a directory picker", () => {
    const file = new File(["x"], "main.go");
    Object.defineProperty(file, "webkitRelativePath", { value: "proj/src/main.go" });
    expect(pickedPath(file)).toBe("proj/src/main.go");
  });

  it("falls back to the bare filename", () => {
    expect(pickedPath(new File(["x"], "a.txt"))).toBe("a.txt");
  });
});

describe("duplicatePaths", () => {
  const pending = (...paths: string[]) => paths.map((path) => ({ file: new File(["x"], "f"), path }));

  it("lists each repeated path once", () => {
    expect(duplicatePaths(pending("a", "b/c", "a", "b/c", "a", "ok"))).toEqual(["a", "b/c"]);
  });

  it("is empty when every path is unique", () => {
    expect(duplicatePaths(pending("a", "b"))).toEqual([]);
  });
});
