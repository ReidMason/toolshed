import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";

const photoExtension = /\.(jpe?g|arw|srf|sr2)$/i;

export const exifHeadBytes = 1 << 20;

export function layoutSignature(files: CardFile[]): string {
  const folders = new Set<string>();
  for (const { path } of files) {
    const dirs = path.split("/").slice(0, -1).slice(0, 2);
    if (dirs.length > 0) folders.add(dirs.map((dir) => dir.replace(/^\d{3}(?=[A-Za-z])/, "NNN")).join("/"));
  }
  return [...folders].sort().join("|");
}

export function firstPhoto(files: CardFile[]): CardFile | undefined {
  return files.find(({ path }) => photoExtension.test(path));
}
