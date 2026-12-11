import { completeImport, startImport } from "@/api/sdk.gen";
import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";

export interface ImportLabel {
  cameraId?: string;
  layoutSignature?: string;
}

export async function uploadCard(files: CardFile[], label: ImportLabel, onProgress: (done: number) => void): Promise<string> {
  const { data: started } = await startImport({ body: label, throwOnError: true });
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
