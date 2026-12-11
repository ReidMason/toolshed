import { completeImport, startImport } from "@/api/sdk.gen";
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

export type UploadOutcome = { id: string; failed: string[] };

export interface ImportLabel {
  cameraId?: string;
  layoutSignature?: string;
}

export async function uploadCard(
  files: CardFile[],
  label: ImportLabel,
  onProgress: (index: number, loaded: number) => void,
): Promise<UploadOutcome> {
  const cardSize = files.reduce((total, { file }) => total + file.size, 0);
  const { data: started, error } = await startImport({ body: { ...label, cardSize } });
  if (!started) throw new ImportRefusedError(typeof error === "string" && error ? error : "Could not start the Import.");
  const base = `/api/camera-ingester/imports/${started.id}`;
  const failed: string[] = [];
  for (const [index, { file, path }] of files.entries()) {
    onProgress(index, 0);
    const sha256 = await sha256Hex(file);
    const outcome = await putFile(`${base}/media?path=${encodeURIComponent(path)}`, file, sha256, (loaded) => onProgress(index, loaded));
    if (outcome === "failed") failed.push(path);
    onProgress(index, file.size);
  }
  if (failed.length === 0) await completeImport({ path: { id: started.id }, throwOnError: true });
  return { id: started.id, failed };
}
