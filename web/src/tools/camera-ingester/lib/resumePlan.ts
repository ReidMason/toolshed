import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";

export function pendingFiles(files: CardFile[], verified: { path: string; size: number; modifiedAt: number }[]): CardFile[] {
  const seen = new Set(verified.map((v) => `${v.path}\0${v.size}\0${v.modifiedAt}`));
  return files.filter(({ path, file }) => !seen.has(`${path}\0${file.size}\0${file.lastModified}`));
}
