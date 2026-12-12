import type { ScanResult } from "@/api/types.gen";

const plural = (n: number, noun: string) => `${n} ${noun}${n === 1 ? "" : "s"}`;

export function scanSummary(result: ScanResult): string {
  const parts = [`${result.added} new`];
  if (result.changed > 0) parts.push(`${result.changed} changed`);
  if (result.removed > 0) parts.push(`${result.removed} removed`);
  parts.push(`${result.unchanged} unchanged`);
  if (result.unreadable.length > 0) parts.push(`${plural(result.unreadable.length, "unreadable file")}`);
  return `Scan complete: ${parts.join(", ")}.`;
}
