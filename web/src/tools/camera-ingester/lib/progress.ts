export type FileProgress = { size: number; loaded: number };

export function filePercent({ size, loaded }: FileProgress): number {
  if (size === 0) return 100;
  return Math.floor((loaded / size) * 100);
}

export function overallPercent(files: FileProgress[]): number {
  const total = files.reduce((sum, f) => sum + f.size, 0);
  if (total === 0) return 0;
  const loaded = files.reduce((sum, f) => sum + f.loaded, 0);
  return Math.floor((loaded / total) * 100);
}
