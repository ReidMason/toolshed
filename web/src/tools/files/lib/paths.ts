export interface PendingFile {
  file: File;
  path: string;
}

export interface DropEntry {
  isFile: boolean;
  isDirectory: boolean;
  name: string;
  file?: (resolve: (file: File) => void, reject?: (error: unknown) => void) => void;
  createReader?: () => {
    readEntries: (resolve: (entries: DropEntry[]) => void, reject?: (error: unknown) => void) => void;
  };
}

const readFile = (entry: DropEntry) =>
  new Promise<File>((resolve, reject) => entry.file?.(resolve, reject));

async function readAll(entry: DropEntry): Promise<DropEntry[]> {
  const reader = entry.createReader?.();
  const all: DropEntry[] = [];
  if (!reader) return all;
  for (;;) {
    const batch = await new Promise<DropEntry[]>((resolve, reject) => reader.readEntries(resolve, reject));
    if (batch.length === 0) return all;
    all.push(...batch);
  }
}

async function walk(entry: DropEntry, prefix: string): Promise<PendingFile[]> {
  const path = prefix + entry.name;
  if (entry.isFile) return [{ file: await readFile(entry), path }];
  const children = await readAll(entry);
  const nested = await Promise.all(children.map((child) => walk(child, `${path}/`)));
  return nested.flat();
}

export async function collectDropped(entries: DropEntry[]): Promise<PendingFile[]> {
  const nested = await Promise.all(entries.map((entry) => walk(entry, "")));
  return nested.flat();
}

export function pickedPath(file: File): string {
  return file.webkitRelativePath || file.name;
}

export function duplicatePaths(pending: PendingFile[]): string[] {
  const seen = new Set<string>();
  const dupes = new Set<string>();
  for (const { path } of pending) {
    if (seen.has(path)) dupes.add(path);
    seen.add(path);
  }
  return [...dupes];
}
