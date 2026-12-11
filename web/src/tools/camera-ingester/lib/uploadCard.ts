import { checkMedia, completeImport, startImport } from "@/api/sdk.gen";
import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";
import { sha256Hex } from "@/tools/camera-ingester/lib/hashFile";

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
  onProgress: (done: number) => void,
  { importAnyway = false }: { importAnyway?: boolean } = {},
): Promise<UploadOutcome> {
  const cardSize = files.reduce((total, { file }) => total + file.size, 0);
  const { data: started, error } = await startImport({ body: { cardSize } });
  if (!started) throw new ImportRefusedError(typeof error === "string" && error ? error : "Could not start the Import.");
  const base = `/api/camera-ingester/imports/${started.id}`;
  const failed: string[] = [];
  let done = 0;
  let skipped = 0;
  for (const card of files) {
    const { file, path } = card;
    let hashed: Promise<string> | undefined;
    const hash = () => (hashed ??= sha256Hex(file));
    if (!importAnyway && (await alreadyStored(started.id, card, hash))) {
      skipped++;
      onProgress(++done);
      continue;
    }
    const headers: Record<string, string> = { "X-Content-SHA256": await hash() };
    if (file.type) headers["Content-Type"] = file.type;
    const query = `path=${encodeURIComponent(path)}&modifiedAt=${file.lastModified}`;
    const response = await fetch(`${base}/media?${query}`, { method: "PUT", headers, body: file });
    if (!response.ok) throw new Error(`Upload failed for ${path}`);
    const result = (await response.json()) as { outcome: string };
    if (result.outcome === "failed") failed.push(path);
    onProgress(++done);
  }
  if (failed.length === 0) await completeImport({ path: { id: started.id }, throwOnError: true });
  return { id: started.id, failed, skipped };
}
