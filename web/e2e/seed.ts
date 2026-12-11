import { createHash } from "node:crypto";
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

async function putMedia(request: APIRequestContext, id: string, path: string, content: string) {
  const data = Buffer.from(content);
  const headers = { "X-Content-SHA256": createHash("sha256").update(data).digest("hex") };
  await request.put(`/api/camera-ingester/imports/${id}/media`, { params: { path }, headers, data });
}

async function createImport(request: APIRequestContext, path = "DCIM/100MSDCF/DSC00001.ARW"): Promise<string> {
  const started = await request.post("/api/camera-ingester/imports", { data: { cardSize: 0 } });
  const { id } = (await started.json()) as { id: string };
  await putMedia(request, id, path, "raw");
  await putMedia(request, id, "MISC/notes.txt", "x");
  await request.post(`/api/camera-ingester/imports/${id}/complete`);
  return id;
}

export async function seedWorstCaseData(
  request: APIRequestContext,
): Promise<{ bundleId: string; snippetId: string; importId: string }> {
  return {
    importId: await createImport(request, `${"deeply/nested/directory/".repeat(8)}${"very-long-file-name-".repeat(6)}.ARW`),
    bundleId: await createBundle(request, `${longName}bundle`, longPath),
    snippetId: await createSnippet(
      request,
      `${longName}snippet`,
      `${"unbroken-long-line-".repeat(40)}\nshort line\n${"word ".repeat(120)}`,
    ),
  };
}
