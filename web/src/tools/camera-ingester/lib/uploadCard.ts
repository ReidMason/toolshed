import { completeImport, getMediaOffset, listImports, listVerifiedMedia, startImport } from "@/api/sdk.gen";
import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";
import { sha256Hex } from "@/tools/camera-ingester/lib/hashFile";
import { pendingFiles } from "@/tools/camera-ingester/lib/resumePlan";

export class ImportRefusedError extends Error {}

export type UploadOutcome = { id: string; failed: string[] };

const CHUNK_SIZE = 8 * 1024 * 1024;
const MAX_ATTEMPTS = 5;

const pause = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

async function openImport(files: CardFile[]): Promise<{ id: string; todo: CardFile[] }> {
  const { data: imports } = await listImports({ throwOnError: true });
  const interrupted = imports.find((imp) => imp.status === "importing");
  if (interrupted) {
    const { data: verified } = await listVerifiedMedia({ path: { id: interrupted.id }, throwOnError: true });
    return { id: interrupted.id, todo: pendingFiles(files, verified) };
  }
  const cardSize = files.reduce((total, { file }) => total + file.size, 0);
  const { data: started, error } = await startImport({ body: { cardSize } });
  if (!started) throw new ImportRefusedError(typeof error === "string" && error ? error : "Could not start the Import.");
  return { id: started.id, todo: files };
}

async function receivedOffset(id: string, path: string): Promise<number> {
  const { data } = await getMediaOffset({ path: { id }, query: { path }, throwOnError: true });
  return data.offset;
}

async function uploadFile(id: string, { file, path }: CardFile): Promise<string> {
  const headers: Record<string, string> = { "X-Content-SHA256": await sha256Hex(file) };
  if (file.type) headers["Content-Type"] = file.type;
  let offset = await receivedOffset(id, path);
  let attempts = 0;
  for (;;) {
    const end = Math.min(offset + CHUNK_SIZE, file.size);
    const last = end === file.size;
    const query = new URLSearchParams({ path, offset: String(offset) });
    if (!last) query.set("more", "1");
    try {
      const response = await fetch(`/api/camera-ingester/imports/${id}/media?${query}`, {
        method: "PUT",
        headers,
        body: file.slice(offset, end),
      });
      if (response.status === 409) {
        offset = await receivedOffset(id, path);
        continue;
      }
      if (!response.ok) throw new Error(`Upload failed for ${path}`);
      const result = (await response.json()) as { outcome: string };
      if (last || result.outcome === "ignored") return result.outcome;
      offset = end;
      attempts = 0;
    } catch (error) {
      if (++attempts >= MAX_ATTEMPTS) throw error;
      await pause(1000 * attempts);
      offset = await receivedOffset(id, path).catch(() => offset);
    }
  }
}

export async function uploadCard(files: CardFile[], onProgress: (done: number) => void): Promise<UploadOutcome> {
  const { id, todo } = await openImport(files);
  const failed: string[] = [];
  let done = files.length - todo.length;
  onProgress(done);
  for (const card of todo) {
    if ((await uploadFile(id, card)) === "failed") failed.push(card.path);
    onProgress(++done);
  }
  if (failed.length === 0) await completeImport({ path: { id }, throwOnError: true });
  return { id, failed };
}
