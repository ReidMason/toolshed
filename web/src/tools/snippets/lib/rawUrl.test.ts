import { describe, expect, it } from "vitest";

import { snippetRawUrl } from "@/tools/snippets/lib/rawUrl";

describe("snippetRawUrl", () => {
  it("points at the raw endpoint with the id encoded", () => {
    expect(snippetRawUrl("a/b")).toBe("/api/snippets/snippets/a%2Fb/raw");
  });
});
