import { checkMedia, completeImport, startImport } from "@/api/sdk.gen";
import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";
import { sha256Hex } from "@/tools/camera-ingester/lib/hashFile";

function putFile(url: string, file: File, sha256: string, onLoaded: (loaded: number) => void): Promise<string> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("PUT", url);
    xhr.setRequestHeader("X-Content-SHA256", sha256);
    if (file.type) xhr.setRequestHeader("Content-Type", file.type);
    xhr.upload.onprogress = (event) => onLoaded(event.loaded);
    xhr.onload = () => (xhr.status >= 200 && xhr.status < 300 ? resolve((JSON.parse(xhr.responseText) as { outcome: string }).outcome) : reject(new Error(`Upload failed (${xhr.status})`)));
    xhr.onerror = () => reject(new Error("Upload failed"));
    xhr.send(file);
  });
}

export class ImportRefusedError extends Error {}

export type UploadOutcome = { id: string; failed: string[]; skipped: number };

async function alreadyStored(importId: string, { file, path }: CardFile, hash: () => Promise<string>): Promise<boolean> {
  const body = { path, size: file.size, modifiedAt: file.lastModified };
  const first = await checkMedia({ path: { id: importId }, body, throwOnError: true });
  if (first.data.outcome !== "hash-needed") return false;
  const second = await checkMedia({ path: { id: importId }, body: { ...body, sha256: await hash() }, throwOnError: true });
  return second.data.outcome === "skipped";
}

export async function uploadCard(
  files: CardFile[],
  onProgress: (index: number, loaded: number) => void,
  { importAnyway = false }: { importAnyway?: boolean } = {},
): Promise<UploadOutcome> {
  const cardSize = files.reduce((total, { file }) => total + file.size, 0);
  const { data: started, error } = await startImport({ body: { cardSize } });
  if (!started) throw new ImportRefusedError(typeof error === "string" && error ? error : "Could not start the Import.");
  const base = `/api/camera-ingester/imports/${started.id}`;
  const failed: string[] = [];
  let skipped = 0;
  for (const [index, card] of files.entries()) {
    const { file, path } = card;
    onProgress(index, 0);
    let hashed: Promise<string> | undefined;
    const hash = () => (hashed ??= sha256Hex(file));
    if (!importAnyway && (await alreadyStored(started.id, card, hash))) {
      skipped++;
      onProgress(index, file.size);
      continue;
    }
    const query = `path=${encodeURIComponent(path)}&modifiedAt=${file.lastModified}`;
    const outcome = await putFile(`${base}/media?${query}`, file, await hash(), (loaded) => onProgress(index, loaded));
    if (outcome === "failed") failed.push(path);
    onProgress(index, file.size);
  }
  if (failed.length === 0) await completeImport({ path: { id: started.id }, throwOnError: true });
  return { id: started.id, failed, skipped };
}
