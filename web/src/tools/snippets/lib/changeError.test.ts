import { describe, expect, it } from "vitest";

import { changeErrorMessage } from "@/tools/snippets/lib/changeError";

describe("changeErrorMessage", () => {
  it("explains a Snippet that no longer exists", () => {
    expect(changeErrorMessage(404)).toBe("This Snippet no longer exists.");
  });

  it("explains a blank name", () => {
    expect(changeErrorMessage(400)).toBe("Enter a name for the Snippet.");
  });

  it("falls back for anything else", () => {
    expect(changeErrorMessage(500)).toBe("Something went wrong.");
    expect(changeErrorMessage(undefined)).toBe("Something went wrong.");
  });
});
