import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useRef, useState } from "react";

import { createBundle, listBundles } from "@/api/sdk.gen";
import { type DropEntry, type PendingFile, collectDropped, pickedPath } from "@/tools/files/lib/paths";
import { formatSize } from "@/tools/files/lib/size";

const bundlesKey = ["files", "bundles"];

function duplicatePathsOf(error: unknown): string[] | null {
  if (typeof error !== "object" || error === null || !("paths" in error)) return null;
  const { paths } = error;
  return Array.isArray(paths) ? paths.map(String) : null;
}

function SaveError({ error }: { error: unknown }) {
  const paths = duplicatePathsOf(error);
  if (!paths) return <p className="text-red-400">Save failed</p>;
  return (
    <div className="text-red-400">
      <p>Duplicate paths, nothing was saved:</p>
      <ul className="list-disc pl-5">
        {paths.map((path) => (
          <li key={path}>{path}</li>
        ))}
      </ul>
    </div>
  );
}

function Uploader() {
  const queryClient = useQueryClient();
  const input = useRef<HTMLInputElement>(null);
  const dirInput = useRef<HTMLInputElement>(null);
  const [pending, setPending] = useState<PendingFile[]>([]);
  const [name, setName] = useState("");
  const [dragging, setDragging] = useState(false);

  const save = useMutation({
    mutationFn: async () => {
      const body = new FormData();
      body.append("name", name);
      for (const { file, path } of pending) body.append("file", file, path);
      const { data } = await createBundle({
        body: body as never,
        bodySerializer: (formData: unknown) => formData as FormData,
        throwOnError: true,
      });
      return data;
    },
    onSuccess: async () => {
      setPending([]);
      setName("");
      await queryClient.invalidateQueries({ queryKey: bundlesKey });
    },
  });

  const addPicked = (files: FileList | null) => {
    if (files) setPending((current) => [...current, ...[...files].map((file) => ({ file, path: pickedPath(file) }))]);
  };

  const addDropped = async (items: DataTransferItemList) => {
    const entries = [...items].flatMap((item) => item.webkitGetAsEntry() ?? []) as unknown as DropEntry[];
    const dropped = await collectDropped(entries);
    setPending((current) => [...current, ...dropped]);
  };

  return (
    <section className="flex flex-col gap-3">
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
        className={`flex flex-col items-center gap-2 rounded-lg border-2 border-dashed p-8 ${
          dragging ? "border-sky-400" : "border-slate-700"
        }`}
      >
        <p className="text-slate-400">Drop files or a directory here</p>
        <button
          type="button"
          onClick={() => input.current?.click()}
          className="rounded border border-slate-700 px-3 py-1 hover:bg-slate-800"
        >
          Choose files
        </button>
        <button
          type="button"
          onClick={() => dirInput.current?.click()}
          className="rounded border border-slate-700 px-3 py-1 hover:bg-slate-800"
        >
          Choose directory
        </button>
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
      </div>

      {pending.length > 0 && (
        <>
          <ul className="flex flex-col gap-1">
            {pending.map(({ file, path }, index) => (
              <li key={`${path}-${index}`} className="flex items-center gap-3 text-sm">
                <span className="flex-1 truncate">{path}</span>
                <span className="text-slate-400">{formatSize(file.size)}</span>
                <button
                  type="button"
                  aria-label={`Remove ${path}`}
                  onClick={() => setPending((current) => current.filter((_, i) => i !== index))}
                  className="text-red-400 hover:underline"
                >
                  Remove
                </button>
              </li>
            ))}
          </ul>
          <div className="flex items-end gap-3">
            <label className="flex flex-col gap-1 text-sm">
              <span className="text-slate-400">Name</span>
              <input
                value={name}
                placeholder="Random name if blank"
                onChange={(event) => setName(event.target.value)}
                className="w-64 rounded border border-slate-700 bg-slate-900 px-2 py-1 text-slate-100"
              />
            </label>
            <button
              type="button"
              disabled={save.isPending}
              onClick={() => save.mutate()}
              className="rounded bg-sky-600 px-4 py-1 text-white hover:bg-sky-500 disabled:opacity-50"
            >
              {save.isPending ? "Saving" : "Save"}
            </button>
          </div>
        </>
      )}
      {save.isError && <SaveError error={save.error} />}
    </section>
  );
}

function BundleList() {
  const { data, error, isPending } = useQuery({
    queryKey: bundlesKey,
    queryFn: async () => {
      const { data } = await listBundles({ throwOnError: true });
      return data;
    },
  });

  if (isPending) return <p className="text-slate-400">Loading</p>;
  if (error) return <p className="text-red-400">Backend unavailable</p>;
  if (data.length === 0) return <p className="text-slate-400">No Bundles yet. Drop some files above to create one.</p>;

  return (
    <ul className="flex flex-col divide-y divide-slate-800 rounded-lg border border-slate-800">
      {data.map((bundle) => (
        <li key={bundle.id} className="flex flex-wrap items-center gap-x-4 px-4 py-2">
          <Link to="/files/$id" params={{ id: bundle.id }} className="flex-1 font-medium hover:underline">
            {bundle.name}
          </Link>
          <span className="text-sm text-slate-400">
            {bundle.fileCount} {bundle.fileCount === 1 ? "file" : "files"}
          </span>
          <span className="text-sm text-slate-400">{formatSize(bundle.totalSize)}</span>
          <time dateTime={bundle.createdAt} className="text-sm text-slate-400">
            {new Date(bundle.createdAt).toLocaleString()}
          </time>
        </li>
      ))}
    </ul>
  );
}

export function Files() {
  return (
    <div className="flex max-w-3xl flex-col gap-6">
      <h1 className="text-2xl font-semibold">Files</h1>
      <Uploader />
      <BundleList />
    </div>
  );
}
