import { completeImport, startImport } from "@/api/sdk.gen";
import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";

function putFile(url: string, file: File, onLoaded: (loaded: number) => void): Promise<void> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("PUT", url);
    if (file.type) xhr.setRequestHeader("Content-Type", file.type);
    xhr.upload.onprogress = (event) => onLoaded(event.loaded);
    xhr.onload = () => (xhr.status >= 200 && xhr.status < 300 ? resolve() : reject(new Error(`Upload failed (${xhr.status})`)));
    xhr.onerror = () => reject(new Error("Upload failed"));
    xhr.send(file);
  });
}

export class ImportRefusedError extends Error {}

export async function uploadCard(
  files: CardFile[],
  onProgress: (index: number, loaded: number) => void,
): Promise<string> {
  const cardSize = files.reduce((total, { file }) => total + file.size, 0);
  const { data: started, error } = await startImport({ body: { cardSize } });
  if (!started) throw new ImportRefusedError(typeof error === "string" && error ? error : "Could not start the Import.");
  const base = `/api/camera-ingester/imports/${started.id}`;
  for (const [index, { file, path }] of files.entries()) {
    onProgress(index, 0);
    await putFile(`${base}/media?path=${encodeURIComponent(path)}`, file, (loaded) => onProgress(index, loaded));
    onProgress(index, file.size);
  }
  await completeImport({ path: { id: started.id }, throwOnError: true });
  return started.id;
}
