import { describe, expect, it } from "vitest";

import { formatSize } from "@/tools/files/lib/size";

describe("formatSize", () => {
  it("formats bytes without decimals", () => {
    expect(formatSize(0)).toBe("0 B");
    expect(formatSize(1023)).toBe("1023 B");
  });
  it("scales to larger units", () => {
    expect(formatSize(1024)).toBe("1.0 KB");
    expect(formatSize(1536)).toBe("1.5 KB");
    expect(formatSize(5 * 1024 * 1024)).toBe("5.0 MB");
  });
});
