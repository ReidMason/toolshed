import type { PendingFile } from "./paths";

export type PendingGroup =
  | { kind: "file"; name: string; size: number; indices: number[] }
  | { kind: "directory"; name: string; size: number; indices: number[] };

export function groupPending(pending: PendingFile[]): PendingGroup[] {
  const groups: PendingGroup[] = [];
  const directories = new Map<string, PendingGroup>();
  pending.forEach(({ file, path }, index) => {
    const slash = path.indexOf("/");
    if (slash === -1) {
      groups.push({ kind: "file", name: path, size: file.size, indices: [index] });
      return;
    }
    const name = path.slice(0, slash);
    let group = directories.get(name);
    if (!group) {
      group = { kind: "directory", name, size: 0, indices: [] };
      directories.set(name, group);
      groups.push(group);
    }
    group.size += file.size;
    group.indices.push(index);
  });
  return groups;
}
