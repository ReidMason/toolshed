export function snippetRawUrl(id: string): string {
  return `/api/snippets/snippets/${encodeURIComponent(id)}/raw`;
}
