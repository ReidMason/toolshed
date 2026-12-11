import { completeImport, startImport } from "@/api/sdk.gen";
import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";

export class ImportRefusedError extends Error {}

export async function uploadCard(files: CardFile[], onProgress: (done: number) => void): Promise<string> {
  const cardSize = files.reduce((total, { file }) => total + file.size, 0);
  const { data: started, error } = await startImport({ body: { cardSize } });
  if (!started) throw new ImportRefusedError(typeof error === "string" && error ? error : "Could not start the Import.");
  const base = `/api/camera-ingester/imports/${started.id}`;
  let done = 0;
  for (const { file, path } of files) {
    const response = await fetch(`${base}/media?path=${encodeURIComponent(path)}`, {
      method: "PUT",
      headers: file.type ? { "Content-Type": file.type } : undefined,
      body: file,
    });
    if (!response.ok) throw new Error(`Upload failed for ${path}`);
    onProgress(++done);
  }
  await completeImport({ path: { id: started.id }, throwOnError: true });
  return started.id;
}
