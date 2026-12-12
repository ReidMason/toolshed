import { useState } from "react";

import { photoImageUrl, type PhotoImageKind } from "@/tools/culling/lib/photoImageUrl";

export function PhotoImage({ kind, path, className }: { kind: PhotoImageKind; path: string; className: string }) {
  const [failed, setFailed] = useState(false);
  if (failed) {
    return (
      <span className={`flex items-center justify-center bg-slate-900 text-xs text-slate-500 ${className}`}>No preview</span>
    );
  }
  return (
    <img
      src={photoImageUrl(kind, path)}
      alt={path}
      loading="lazy"
      onError={() => setFailed(true)}
      className={`bg-slate-900 object-contain ${className}`}
    />
  );
}
