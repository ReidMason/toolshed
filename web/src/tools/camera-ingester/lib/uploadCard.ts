import { completeImport, startImport } from "@/api/sdk.gen";
import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";
import { sha256Hex } from "@/tools/camera-ingester/lib/hashFile";

export interface ImportLabel {
  cameraId?: string;
  layoutSignature?: string;
}

export class ImportRefusedError extends Error {}

export type UploadOutcome = { id: string; failed: string[] };

export async function uploadCard(files: CardFile[], label: ImportLabel, onProgress: (done: number) => void): Promise<UploadOutcome> {
  const cardSize = files.reduce((total, { file }) => total + file.size, 0);
  const { data: started, error } = await startImport({ body: { ...label, cardSize } });
  if (!started) throw new ImportRefusedError(typeof error === "string" && error ? error : "Could not start the Import.");
  const base = `/api/camera-ingester/imports/${started.id}`;
  const failed: string[] = [];
  let done = 0;
  for (const { file, path } of files) {
    const headers: Record<string, string> = { "X-Content-SHA256": await sha256Hex(file) };
    if (file.type) headers["Content-Type"] = file.type;
    const response = await fetch(`${base}/media?path=${encodeURIComponent(path)}`, { method: "PUT", headers, body: file });
    if (!response.ok) throw new Error(`Upload failed for ${path}`);
    const result = (await response.json()) as { outcome: string };
    if (result.outcome === "failed") failed.push(path);
    onProgress(++done);
  }
  if (failed.length === 0) await completeImport({ path: { id: started.id }, throwOnError: true });
  return { id: started.id, failed };
}
