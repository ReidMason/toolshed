import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";

export function pendingFiles(files: CardFile[], verified: { path: string; size: number }[]): CardFile[] {
  const sizes = new Map(verified.map((v) => [v.path, v.size]));
  return files.filter(({ path, file }) => sizes.get(path) !== file.size);
}
