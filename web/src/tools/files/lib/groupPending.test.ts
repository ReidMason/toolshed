import { describe, expect, it } from "vitest";
import { groupPending } from "./groupPending";

const pending = (path: string, size: number) => ({ file: { size } as File, path });

describe("groupPending", () => {
  it("keeps loose files individual and collapses a directory into one group", () => {
    const groups = groupPending([
      pending("notes.txt", 5),
      pending("photos/a.jpg", 10),
      pending("photos/2024/b.jpg", 20),
    ]);
    expect(groups).toEqual([
      { kind: "file", name: "notes.txt", size: 5, indices: [0] },
      { kind: "directory", name: "photos", size: 30, indices: [1, 2] },
    ]);
  });

  it("merges files of the same top-level directory added in separate drops", () => {
    const groups = groupPending([pending("a/x", 1), pending("b.txt", 1), pending("a/y", 1)]);
    expect(groups.map((g) => [g.name, g.indices])).toEqual([
      ["a", [0, 2]],
      ["b.txt", [1]],
    ]);
  });
});
