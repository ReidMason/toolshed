import { describe, expect, it } from "vitest";
import { randomName } from "./randomName";

describe("randomName", () => {
  it("joins an adjective and a noun with a hyphen", () => {
    expect(randomName(() => 0)).toBe("brave-otter");
  });

  it("stays in range at the top of the random interval", () => {
    expect(randomName(() => 0.999999)).toBe("bold-wombat");
  });
});
