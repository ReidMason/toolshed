import type { CardFile } from "@/tools/camera-ingester/lib/cardFiles";

export type Classification = { media: true } | { media: false; reason: "unsupported" | "thumbnail" | "proxy" };

// Mirrors the server's classify rules so ignored files are never uploaded.
const extensions = new Set([".arw", ".srf", ".sr2", ".jpg", ".jpeg", ".hif", ".heif", ".mp4", ".mov", ".xml"]);
const mimeTypes = new Set(["image/jpeg", "image/heif", "video/mp4", "video/quicktime", "text/xml", "application/xml"]);

export function classifyCardFile(path: string, mimeType: string): Classification {
  for (const segment of path.split("/")) {
    const folder = segment.toUpperCase();
    if (folder === "THMBNL") return { media: false, reason: "thumbnail" };
    if (folder === "SUB") return { media: false, reason: "proxy" };
  }
  const dot = path.lastIndexOf(".");
  if (dot >= 0 && extensions.has(path.slice(dot).toLowerCase())) return { media: true };
  if (mimeTypes.has(mimeType.split(";")[0].trim().toLowerCase())) return { media: true };
  return { media: false, reason: "unsupported" };
}

export type IgnoredCardFile = { path: string; reason: "unsupported" | "thumbnail" | "proxy" };

export function splitCard(files: CardFile[]): { media: CardFile[]; ignored: IgnoredCardFile[] } {
  const media: CardFile[] = [];
  const ignored: IgnoredCardFile[] = [];
  for (const card of files) {
    const result = classifyCardFile(card.path, card.file.type);
    if (result.media) media.push(card);
    else ignored.push({ path: card.path, reason: result.reason });
  }
  return { media, ignored };
}
