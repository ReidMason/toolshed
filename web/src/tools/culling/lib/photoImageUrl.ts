export type PhotoImageKind = "preview" | "thumbnail";

export function photoImageUrl(kind: PhotoImageKind, path: string): string {
  return `/api/culling/photos/${kind}?path=${encodeURIComponent(path)}`;
}
