import type { APIRequestContext } from "@playwright/test";

const longName = "an-extremely-long-name-".repeat(12);
const longPath = `${"deeply/nested/directory/".repeat(8)}${"very-long-file-name-".repeat(6)}.txt`;

export async function createBundle(request: APIRequestContext, name: string, path = "a.txt"): Promise<string> {
  const response = await request.post("/api/files/bundles", {
    multipart: { name, file: { name: path, mimeType: "text/plain", buffer: Buffer.from("hello") } },
  });
  return ((await response.json()) as { id: string }).id;
}

export async function createSnippet(request: APIRequestContext, name: string, content = "hello"): Promise<string> {
  const response = await request.post("/api/snippets/snippets", { data: { name, content } });
  return ((await response.json()) as { id: string }).id;
}

export async function seedWorstCaseData(request: APIRequestContext): Promise<{ bundleId: string; snippetId: string }> {
  return {
    bundleId: await createBundle(request, `${longName}bundle`, longPath),
    snippetId: await createSnippet(
      request,
      `${longName}snippet`,
      `${"unbroken-long-line-".repeat(40)}\nshort line\n${"word ".repeat(120)}`,
    ),
  };
}
