import { describe, expect, it } from "vitest";

import { sha256Hex } from "@/tools/camera-ingester/lib/hashFile";

describe("sha256Hex", () => {
  it("hashes a file to the known SHA-256 hex digest", async () => {
    const digest = await sha256Hex(new File(["abc"], "a.txt"));
    expect(digest).toBe("ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad");
  });

  it("hashes an empty file", async () => {
    const digest = await sha256Hex(new File([], "empty"));
    expect(digest).toBe("e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855");
  });

  it("streams files larger than one chunk", async () => {
    const digest = await sha256Hex(new File([new Uint8Array(5 * 1024 * 1024)], "big"));
    expect(digest).toBe("c036cbb7553a909f8b8877d4461924307f27ecb66cff928eeeafd569c3887e29");
  });
});
