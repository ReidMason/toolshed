import { describe, expect, it } from "vitest";

import { saveErrorMessage } from "@/tools/snippets/lib/saveError";

describe("saveErrorMessage", () => {
  it("explains empty content", () => {
    expect(saveErrorMessage(400)).toBe("Enter some text to save.");
  });

  it("explains oversized content", () => {
    expect(saveErrorMessage(413)).toBe("That text is over the 1 MB limit.");
  });

  it("falls back for anything else", () => {
    expect(saveErrorMessage(undefined)).toBe("Save failed.");
  });
});
