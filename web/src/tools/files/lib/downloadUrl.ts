export function fileDownloadUrl(bundleId: string, path: string): string {
  const encoded = path.split("/").map(encodeURIComponent).join("/");
  return `/api/files/bundles/${encodeURIComponent(bundleId)}/files/${encoded}`;
}
