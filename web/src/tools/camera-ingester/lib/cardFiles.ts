export interface CardFile {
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

export function cardPath(relativePath: string): string {
  const slash = relativePath.indexOf("/");
  return slash < 0 ? relativePath : relativePath.slice(slash + 1);
}

export function pickedCardFiles(files: FileList): CardFile[] {
  return [...files].map((file) => ({ file, path: cardPath(file.webkitRelativePath || file.name) }));
}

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

async function walk(entry: DropEntry, prefix: string): Promise<CardFile[]> {
  const path = prefix + entry.name;
  if (entry.isFile) {
    const file = await new Promise<File>((resolve, reject) => entry.file?.(resolve, reject));
    return [{ file, path }];
  }
  const children = await readAll(entry);
  return (await Promise.all(children.map((child) => walk(child, `${path}/`)))).flat();
}

export async function collectDropped(entries: DropEntry[]): Promise<CardFile[]> {
  const files = (await Promise.all(entries.map((entry) => walk(entry, "")))).flat();
  return files.map(({ file, path }) => ({ file, path: cardPath(path) }));
}
