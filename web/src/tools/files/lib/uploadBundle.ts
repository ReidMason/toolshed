import type { PendingFile } from "@/tools/files/lib/paths";

export class UploadError extends Error {
  constructor(
    message: string,
    readonly paths: string[] | null = null,
  ) {
    super(message);
  }
}

export class UploadCancelled extends Error {}

export interface Upload {
  promise: Promise<void>;
  cancel: () => void;
}

function conflictPaths(xhr: XMLHttpRequest): string[] | null {
  try {
    const { paths } = JSON.parse(xhr.responseText) as { paths?: unknown };
    return Array.isArray(paths) ? paths.map(String) : null;
  } catch {
    return null;
  }
}

export function uploadBundle(name: string, pending: PendingFile[], onProgress: (fraction: number) => void): Upload {
  const xhr = new XMLHttpRequest();
  const body = new FormData();
  body.append("name", name);
  for (const { file, path } of pending) body.append("file", file, path);

  const promise = new Promise<void>((resolve, reject) => {
    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) onProgress(event.loaded / event.total);
    };
    xhr.onload = () => {
      if (xhr.status === 201) resolve();
      else reject(new UploadError("Save failed", xhr.status === 409 ? conflictPaths(xhr) : null));
    };
    xhr.onerror = () => reject(new UploadError("Save failed"));
    xhr.onabort = () => reject(new UploadCancelled());
    xhr.open("POST", "/api/files/bundles");
    xhr.send(body);
  });
  return { promise, cancel: () => xhr.abort() };
}
