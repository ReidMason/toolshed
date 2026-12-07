import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { groupPending } from "@/tools/files/lib/groupPending";
import {
  type DropEntry,
  type PendingFile,
  collectDropped,
  duplicatePaths,
  pickedPath,
} from "@/tools/files/lib/paths";
import { bundlesKey } from "@/tools/files/lib/queryKeys";
import { randomName } from "@/lib/randomName";
import { formatSize } from "@/tools/files/lib/size";
import { type Upload, UploadCancelled, UploadError, uploadBundle } from "@/tools/files/lib/uploadBundle";

function DuplicateList({ paths }: { paths: string[] }) {
  return (
    <div className="text-red-400">
      <p>Duplicate paths, nothing will be saved:</p>
      <ul className="list-disc pl-5">
        {paths.map((path) => (
          <li key={path} className="break-all">{path}</li>
        ))}
      </ul>
    </div>
  );
}

function SaveError({ error }: { error: unknown }) {
  const paths = error instanceof UploadError ? error.paths : null;
  if (!paths) return <p className="text-red-400">Save failed</p>;
  return <DuplicateList paths={paths} />;
}

function Uploader({ onSaved }: { onSaved: () => void }) {
  const queryClient = useQueryClient();
  const input = useRef<HTMLInputElement>(null);
  const dirInput = useRef<HTMLInputElement>(null);
  const [pending, setPending] = useState<PendingFile[]>([]);
  const [name, setName] = useState("");
  const [suggestedName, setSuggestedName] = useState(randomName);
  const [dragging, setDragging] = useState(false);
  const [progress, setProgress] = useState(0);
  const upload = useRef<Upload | null>(null);
  const duplicates = duplicatePaths(pending);

  useEffect(() => () => upload.current?.cancel(), []);

  const save = useMutation({
    mutationFn: async () => {
      setProgress(0);
      upload.current = uploadBundle(name.trim() || suggestedName, pending, setProgress);
      await upload.current.promise;
    },
    onSuccess: async () => {
      setPending([]);
      setName("");
      setSuggestedName(randomName());
      await queryClient.invalidateQueries({ queryKey: bundlesKey });
      onSaved();
    },
  });
  const cancelled = save.error instanceof UploadCancelled;

  const addPicked = (files: FileList | null) => {
    if (files) setPending((current) => [...current, ...[...files].map((file) => ({ file, path: pickedPath(file) }))]);
  };

  const addDropped = async (items: DataTransferItemList) => {
    const entries = [...items].flatMap((item) => item.webkitGetAsEntry() ?? []) as unknown as DropEntry[];
    const dropped = await collectDropped(entries);
    setPending((current) => [...current, ...dropped]);
  };

  const totalSize = pending.reduce((sum, { file }) => sum + file.size, 0);
  const hiddenInputs = (
    <>
      <input
        ref={dirInput}
        type="file"
        webkitdirectory=""
        hidden
        onChange={(event) => {
          addPicked(event.target.files);
          event.target.value = "";
        }}
      />
      <input
        ref={input}
        type="file"
        multiple
        hidden
        onChange={(event) => {
          addPicked(event.target.files);
          event.target.value = "";
        }}
      />
    </>
  );

  return (
    <div className="flex flex-col gap-4 p-5">
      <div
        onDragOver={(event) => {
          event.preventDefault();
          setDragging(true);
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={(event) => {
          event.preventDefault();
          setDragging(false);
          void addDropped(event.dataTransfer.items);
        }}
        className={`flex flex-wrap items-center gap-4 rounded-lg border-2 border-dashed transition-colors ${
          pending.length === 0 ? "flex-col justify-center px-6 py-10 text-center" : "flex-row px-4 py-3"
        } ${dragging ? "border-sky-400 bg-sky-400/10" : "border-slate-700"}`}
      >
        {pending.length === 0 && <UploadIcon className="h-8 w-8 text-slate-500" />}
        <p className={pending.length === 0 ? "text-slate-300" : "flex-1 text-sm text-slate-400"}>
          {pending.length === 0 ? "Drop files or a directory here" : "Drop more to add them"}
        </p>
        <div className="flex flex-wrap justify-center gap-2">
          <button
            type="button"
            onClick={() => input.current?.click()}
            className="min-h-11 rounded-md border border-slate-600 px-3 text-sm hover:bg-slate-800"
          >
            Choose files
          </button>
          <button
            type="button"
            onClick={() => dirInput.current?.click()}
            className="min-h-11 rounded-md border border-slate-600 px-3 text-sm hover:bg-slate-800"
          >
            Choose directory
          </button>
        </div>
        {hiddenInputs}
      </div>

      {pending.length > 0 && (
        <>
          <ul className="flex max-h-64 flex-col overflow-y-auto rounded-lg bg-slate-950/50 p-1">
            {groupPending(pending).map((group) => (
              <li
                key={`${group.kind}-${group.name}`}
                className="group flex items-center gap-2 rounded-md pl-3 text-sm hover:bg-slate-800/60"
              >
                {group.kind === "directory" ? (
                  <FolderIcon className="h-4 w-4 shrink-0 text-sky-400" />
                ) : (
                  <FileIcon className="h-4 w-4 shrink-0 text-slate-500" />
                )}
                <span title={group.name} className="min-w-0 flex-1 truncate">{group.name}</span>
                {group.kind === "directory" && (
                  <span className="rounded-full bg-slate-800 px-2 py-0.5 text-xs text-slate-300">
                    {group.indices.length} {group.indices.length === 1 ? "file" : "files"}
                  </span>
                )}
                <span className="w-16 shrink-0 text-right tabular-nums text-slate-400">{formatSize(group.size)}</span>
                <button
                  type="button"
                  aria-label={`Remove ${group.name}`}
                  onClick={() => {
                    const removed = new Set(group.indices);
                    setPending((current) => current.filter((_, i) => !removed.has(i)));
                  }}
                  className="inline-flex min-h-11 min-w-11 items-center justify-center rounded text-slate-500 hover:bg-slate-700 hover:text-red-400 focus-visible:outline focus-visible:outline-2 focus-visible:outline-sky-400"
                >
                  <CloseIcon className="h-4 w-4" />
                </button>
              </li>
            ))}
          </ul>
          {duplicates.length > 0 && <DuplicateList paths={duplicates} />}
          <div className="flex flex-wrap items-end gap-3 border-t border-slate-800 pt-4">
            <label className="flex min-w-0 basis-full flex-col sm:basis-48 sm:flex-1 gap-1 text-sm">
              <span className="text-slate-400">Bundle name</span>
              <input
                value={name}
                placeholder={suggestedName}
                onChange={(event) => setName(event.target.value)}
                className="min-h-11 w-full min-w-0 rounded-md border border-slate-700 bg-slate-950 px-3 text-slate-100 placeholder:italic placeholder:text-slate-500 focus:border-sky-400 focus:outline-none"
              />
            </label>
            <p className="pb-2 text-sm tabular-nums text-slate-400">
              {pending.length} {pending.length === 1 ? "file" : "files"} · {formatSize(totalSize)}
            </p>
            {save.isPending && (
              <button
                type="button"
                onClick={() => upload.current?.cancel()}
                className="min-h-11 rounded-md border border-slate-600 px-4 hover:bg-slate-800"
              >
                Cancel
              </button>
            )}
            <button
              type="button"
              disabled={save.isPending || duplicates.length > 0}
              onClick={() => save.mutate()}
              className="min-h-11 rounded-md bg-sky-600 px-5 font-medium text-white hover:bg-sky-500 disabled:opacity-50"
            >
              {save.isPending ? "Saving" : "Save Bundle"}
            </button>
          </div>
          {save.isPending && (
            <progress
              value={progress}
              max={1}
              aria-label="Upload progress"
              className="h-1.5 w-full overflow-hidden rounded-full [&::-moz-progress-bar]:bg-sky-500 [&::-webkit-progress-bar]:bg-slate-800 [&::-webkit-progress-value]:bg-sky-500"
            />
          )}
        </>
      )}
      {save.isError && !cancelled && <SaveError error={save.error} />}
    </div>
  );
}

const iconProps = { viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", strokeWidth: 1.75, "aria-hidden": true };

function UploadIcon({ className }: { className: string }) {
  return (
    <svg {...iconProps} className={className}>
      <path d="M12 16V4m0 0-4 4m4-4 4 4M4 16v3a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-3" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

function FolderIcon({ className }: { className: string }) {
  return (
    <svg {...iconProps} className={className}>
      <path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z" strokeLinejoin="round" />
    </svg>
  );
}

function FileIcon({ className }: { className: string }) {
  return (
    <svg {...iconProps} className={className}>
      <path d="M7 3h7l5 5v11a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2Z M14 3v5h5" strokeLinejoin="round" />
    </svg>
  );
}

function CloseIcon({ className }: { className: string }) {
  return (
    <svg {...iconProps} className={className}>
      <path d="M6 6l12 12M18 6 6 18" strokeLinecap="round" />
    </svg>
  );
}

export function NewBundleDialog({ onClose }: { onClose: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    dialog.current?.showModal();
  }, []);

  return (
    <dialog
      ref={dialog}
      aria-labelledby="new-bundle"
      onClose={onClose}
      onClick={(event) => {
        if (event.target === event.currentTarget) dialog.current?.close();
      }}
      className="m-auto max-h-[90vh] w-[calc(100%-1rem)] max-w-2xl overflow-y-auto rounded-xl border border-slate-700 bg-slate-900 p-0 text-slate-100 backdrop:bg-slate-950/70 backdrop:backdrop-blur-sm"
    >
      <header className="flex items-center justify-between border-b border-slate-800 py-1 pl-5 pr-2">
        <h2 id="new-bundle" className="text-lg font-semibold">
          New Bundle
        </h2>
        <button
          type="button"
          aria-label="Close"
          onClick={() => dialog.current?.close()}
          className="inline-flex min-h-11 min-w-11 items-center justify-center rounded text-slate-400 hover:bg-slate-800 hover:text-slate-100 focus-visible:outline focus-visible:outline-2 focus-visible:outline-sky-400"
        >
          <CloseIcon className="h-5 w-5" />
        </button>
      </header>
      <Uploader onSaved={() => dialog.current?.close()} />
    </dialog>
  );
}
