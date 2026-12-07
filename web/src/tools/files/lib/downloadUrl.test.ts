import { describe, expect, it } from "vitest";

import { bundleZipUrl, fileDownloadUrl } from "@/tools/files/lib/downloadUrl";

describe("fileDownloadUrl", () => {
  it("keeps directory separators and encodes each segment", () => {
    expect(fileDownloadUrl("abc", "dir/my file#1.txt")).toBe("/api/files/bundles/abc/files/dir/my%20file%231.txt");
  });
});

describe("bundleZipUrl", () => {
  it("points at the zip endpoint", () => {
    expect(bundleZipUrl("abc")).toBe("/api/files/bundles/abc/zip");
  });
});
