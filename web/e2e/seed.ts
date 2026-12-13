import { createHash } from "node:crypto";
import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { expect, type APIRequestContext } from "@playwright/test";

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

const previewJpeg = Buffer.from(
  "/9j/2wCEAAgGBgcGBQgHBwcJCQgKDBQNDAsLDBkSEw8UHRofHh0aHBwgJC4nICIsIxwcKDcpLDAxNDQ0Hyc5PTgyPC4zNDIBCQkJDAsMGA0NGDIhHCEyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMjIyMv/AABEIABAAGAMBIgACEQEDEQH/xAGiAAABBQEBAQEBAQAAAAAAAAAAAQIDBAUGBwgJCgsQAAIBAwMCBAMFBQQEAAABfQECAwAEEQUSITFBBhNRYQcicRQygZGhCCNCscEVUtHwJDNicoIJChYXGBkaJSYnKCkqNDU2Nzg5OkNERUZHSElKU1RVVldYWVpjZGVmZ2hpanN0dXZ3eHl6g4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2drh4uPk5ebn6Onq8fLz9PX29/j5+gEAAwEBAQEBAQEBAQAAAAAAAAECAwQFBgcICQoLEQACAQIEBAMEBwUEBAABAncAAQIDEQQFITEGEkFRB2FxEyIygQgUQpGhscEJIzNS8BVictEKFiQ04SXxFxgZGiYnKCkqNTY3ODk6Q0RFRkdISUpTVFVWV1hZWmNkZWZnaGlqc3R1dnd4eXqCg4SFhoeIiYqSk5SVlpeYmZqio6Slpqeoqaqys7S1tre4ubrCw8TFxsfIycrS09TV1tfY2dri4+Tl5ufo6ery8/T19vf4+fr/2gAMAwEAAhEDEQA/APNrbROny1sW2idPlrrrbROnyVsW2idPkrpr5p5nnZXnO2pyNtonT5atf2J/sV3ltonT5Kt/2J/s15c8013PvcNnP7tan//Z",
  "base64",
);

function tiffCaptured(stamp: string): Buffer {
  const value = Buffer.from(`${stamp}\0`);
  const buf = Buffer.alloc(44 + value.length);
  buf.write("II", 0);
  buf.writeUInt16LE(42, 2);
  buf.writeUInt32LE(8, 4);
  buf.writeUInt16LE(1, 8);
  buf.writeUInt16LE(0x8769, 10);
  buf.writeUInt16LE(4, 12);
  buf.writeUInt32LE(1, 14);
  buf.writeUInt32LE(26, 18);
  buf.writeUInt16LE(1, 26);
  buf.writeUInt16LE(0x9003, 28);
  buf.writeUInt16LE(2, 30);
  buf.writeUInt32LE(value.length, 32);
  buf.writeUInt32LE(44, 36);
  value.copy(buf, 44);
  return Buffer.concat([buf, previewJpeg]);
}

export async function seedCullingPhotos(request: APIRequestContext): Promise<{ burstNumber: number }> {
  const incoming = join(process.env.E2E_DATA_DIR!, "culling", "incoming");
  const longDir = "deeply/nested/directory/".repeat(8);
  const longName = `${longDir}${"very-long-file-name-".repeat(6)}`;
  const photos: [string, string][] = [
    [`${longName}1.ARW`, "2024:05:01 10:00:00"],
    [`${longName}2.ARW`, "2024:05:01 10:00:01"],
    [`${longName}2.JPG`, "2024:05:01 10:00:01"],
    ["lonely.ARW", "2024:05:01 12:00:00"],
    ["pair-1.ARW", "2024:05:01 14:00:00"],
    ["pair-2.ARW", "2024:05:01 14:00:01"],
    ["apart.ARW", "2024:05:01 14:00:06"],
    ["later-1.ARW", "2024:05:01 16:00:00"],
    ["later-2.ARW", "2024:05:01 18:00:00"],
    ["later-3.ARW", "2024:05:01 20:00:00"],
    ["later-4.ARW", "2024:05:01 22:00:00"],
  ];
  for (const [path, stamp] of photos) {
    mkdirSync(dirname(join(incoming, path)), { recursive: true });
    writeFileSync(join(incoming, path), tiffCaptured(stamp));
  }
  await scanAndWait(request);
  const { bursts } = (await (await request.get("/api/culling/bursts")).json()) as { bursts: { number: number; photoCount: number }[] };
  return { burstNumber: bursts.find((b) => b.photoCount === 2)!.number };
}

async function scanAndWait(request: APIRequestContext) {
  await request.post("/api/culling/scan");
  await expect
    .poll(async () => ((await (await request.get("/api/culling/scan")).json()) as { state: string }).state)
    .toBe("done");
}

export async function seedNewLastBurst(request: APIRequestContext, name: string, stamp: string) {
  const incoming = join(process.env.E2E_DATA_DIR!, "culling", "incoming");
  writeFileSync(join(incoming, name), tiffCaptured(stamp));
  await scanAndWait(request);
}
