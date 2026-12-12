import { checkMedia, completeImport, getMediaOffset, listImports, listVerifiedMedia, startImport } from "@/api/sdk.gen";
import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";
import { sha256Hex } from "@/tools/camera-ingester/lib/hashFile";
import type { IgnoredCardFile } from "@/tools/camera-ingester/lib/classify";
import { pendingFiles } from "@/tools/camera-ingester/lib/resumePlan";

type ChunkResponse = { status: number; body: string };

function putChunk(url: string, chunk: Blob, headers: Record<string, string>, onLoaded: (loaded: number) => void): Promise<ChunkResponse> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("PUT", url);
    for (const [name, value] of Object.entries(headers)) xhr.setRequestHeader(name, value);
    xhr.upload.onprogress = (event) => onLoaded(event.loaded);
    xhr.onload = () => resolve({ status: xhr.status, body: xhr.responseText });
    xhr.onerror = () => reject(new Error("Upload failed"));
    xhr.send(chunk);
  });
}

export class ImportRefusedError extends Error {}

export interface ImportLabel {
  cameraId?: string;
  layoutSignature?: string;
}

export type UploadOutcome = { id: string; failed: string[]; skipped: number };

const CHUNK_SIZE = 8 * 1024 * 1024;
const MAX_ATTEMPTS = 5;

const pause = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

async function openImport(files: CardFile[], label: ImportLabel): Promise<{ id: string; todo: Set<CardFile> }> {
  const { data: imports } = await listImports({ throwOnError: true });
  const interrupted = imports.find((imp) => imp.status === "importing");
  if (interrupted) {
    const { data: verified } = await listVerifiedMedia({ path: { id: interrupted.id }, throwOnError: true });
    return { id: interrupted.id, todo: new Set(pendingFiles(files, verified)) };
  }
  const cardSize = files.reduce((total, { file }) => total + file.size, 0);
  const { data: started, error } = await startImport({ body: { ...label, cardSize } });
  if (!started) throw new ImportRefusedError(typeof error === "string" && error ? error : "Could not start the Import.");
  return { id: started.id, todo: new Set(files) };
}

async function receivedOffset(id: string, path: string): Promise<number> {
  const { data } = await getMediaOffset({ path: { id }, query: { path }, throwOnError: true });
  return data.offset;
}

async function alreadyStored(importId: string, { file, path }: CardFile, hash: () => Promise<string>): Promise<boolean> {
  const body = { path, size: file.size, modifiedAt: file.lastModified };
  const first = await checkMedia({ path: { id: importId }, body, throwOnError: true });
  if (first.data.outcome !== "hash-needed") return false;
  const second = await checkMedia({ path: { id: importId }, body: { ...body, sha256: await hash() }, throwOnError: true });
  return second.data.outcome === "skipped";
}

async function uploadFile(id: string, { file, path }: CardFile, hash: () => Promise<string>, onLoaded: (loaded: number) => void): Promise<string> {
  let offset = await receivedOffset(id, path);
  let attempts = 0;
  for (;;) {
    const end = Math.min(offset + CHUNK_SIZE, file.size);
    const last = end === file.size;
    const query = new URLSearchParams({ path, offset: String(offset), modifiedAt: String(file.lastModified) });
    const headers: Record<string, string> = {};
    if (file.type) headers["Content-Type"] = file.type;
    if (last) headers["X-Content-SHA256"] = await hash();
    else query.set("more", "1");
    try {
      const response = await putChunk(`/api/camera-ingester/imports/${id}/media?${query}`, file.slice(offset, end), headers, (loaded) => onLoaded(offset + loaded));
      if (response.status === 409) {
        offset = await receivedOffset(id, path);
        continue;
      }
      if (response.status < 200 || response.status >= 300) throw new Error(`Upload failed for ${path}`);
      const result = JSON.parse(response.body) as { outcome: string };
      if (last || result.outcome === "ignored") return result.outcome;
      offset = end;
      onLoaded(offset);
      attempts = 0;
    } catch (error) {
      if (++attempts >= MAX_ATTEMPTS) throw error;
      await pause(1000 * attempts);
      offset = await receivedOffset(id, path).catch(() => offset);
    }
  }
}

export async function uploadCard(
  files: CardFile[],
  ignored: IgnoredCardFile[],
  label: ImportLabel,
  onProgress: (index: number, loaded: number) => void,
  { importAnyway = false }: { importAnyway?: boolean } = {},
): Promise<UploadOutcome> {
  const { id, todo } = await openImport(files, label);
  const failed: string[] = [];
  let skipped = 0;
  for (const [index, card] of files.entries()) {
    const { file, path } = card;
    if (!todo.has(card)) {
      onProgress(index, file.size);
      continue;
    }
    onProgress(index, 0);
    let hashed: Promise<string> | undefined;
    const hash = () => (hashed ??= sha256Hex(file));
    if (!importAnyway && (await alreadyStored(id, card, hash))) {
      skipped++;
      onProgress(index, file.size);
      continue;
    }
    if ((await uploadFile(id, card, hash, (loaded) => onProgress(index, loaded))) === "failed") failed.push(path);
    onProgress(index, file.size);
  }
  if (failed.length === 0) await completeImport({ path: { id }, body: { expectedMedia: files.length, ignored }, throwOnError: true });
  return { id, failed, skipped };
}
