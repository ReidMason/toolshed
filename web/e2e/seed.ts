import type { APIRequestContext } from "@playwright/test";

const longName = "an-extremely-long-name-".repeat(12);
const longPath = `${"deeply/nested/directory/".repeat(8)}${"very-long-file-name-".repeat(6)}.txt`;

export async function seedWorstCaseData(request: APIRequestContext): Promise<{ snippetId: string }> {
  await request.post("/api/files/bundles", {
    multipart: {
      name: `${longName}bundle`,
      file: { name: longPath, mimeType: "text/plain", buffer: Buffer.from("hello") },
    },
  });
  const snippet = await request.post("/api/snippets/snippets", {
    data: { name: `${longName}snippet`, content: `${"unbroken-long-line-".repeat(40)}\nshort line\n${"word ".repeat(120)}` },
  });
  return { snippetId: (await snippet.json()).id };
}
