import { describe, expect, it } from "vitest";

import { photoImageUrl } from "@/tools/culling/lib/photoImageUrl";

describe("photoImageUrl", () => {
  it("escapes slashes, spaces and query characters in the path", () => {
    expect(photoImageUrl("thumbnail", "trip 1/DSC&1.ARW")).toBe("/api/culling/photos/thumbnail?path=trip%201%2FDSC%261.ARW");
  });

  it("targets the preview endpoint", () => {
    expect(photoImageUrl("preview", "a.ARW")).toBe("/api/culling/photos/preview?path=a.ARW");
  });
});
