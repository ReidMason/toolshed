import type { APIRequestContext } from "@playwright/test";

const longName = "an-extremely-long-name-".repeat(12);
const longPath = `${"deeply/nested/directory/".repeat(8)}${"very-long-file-name-".repeat(6)}.txt`;

export async function seedWorstCaseData(request: APIRequestContext) {
  const bundle = await request.post("/api/files/bundles", {
    multipart: {
      name: `${longName}bundle`,
      file: { name: longPath, mimeType: "text/plain", buffer: Buffer.from("hello") },
    },
  });
  await request.post("/api/snippets/snippets", {
    data: { name: `${longName}snippet`, content: "x".repeat(400) },
  });
  return { bundleId: ((await bundle.json()) as { id: string }).id };
}
