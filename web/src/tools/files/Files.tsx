import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { EllipsisVertical, Plus, Trash2 } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { deleteBundle, listBundles } from "@/api/sdk.gen";
import { NewBundleDialog } from "@/tools/files/NewBundleDialog";
import { bundlesKey } from "@/tools/files/lib/queryKeys";
import { formatSize } from "@/tools/files/lib/size";

function BundleMenu({ id, name }: { id: string; name: string }) {
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  const remove = useMutation({
    mutationFn: async () => {
      await deleteBundle({ path: { id }, throwOnError: true });
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: bundlesKey }),
  });

  useEffect(() => {
    if (!open) return;
    const onPointerDown = (event: PointerEvent) => {
      if (!ref.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  const confirmDelete = () => {
    setOpen(false);
    if (window.confirm(`Delete "${name}" and all its Files? This cannot be undone.`)) remove.mutate();
  };

  return (
    <div ref={ref} className="relative">
      <button
        type="button"
        aria-label={`Actions for ${name}`}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((value) => !value)}
        className="flex min-h-11 min-w-11 items-center justify-center rounded text-slate-400 hover:bg-slate-800 hover:text-slate-200"
      >
        <EllipsisVertical className="h-4 w-4" aria-hidden />
      </button>
      {open && (
        <div
          role="menu"
          className="absolute right-0 z-10 mt-1 w-40 overflow-hidden rounded-md border border-slate-700 bg-slate-900 shadow-lg"
        >
          <button
            type="button"
            role="menuitem"
            onClick={confirmDelete}
            className="flex min-h-11 w-full items-center gap-2 px-3 text-left text-sm text-red-400 hover:bg-slate-800"
          >
            <Trash2 className="h-4 w-4" aria-hidden />
            Delete
          </button>
        </div>
      )}
    </div>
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

  return (
    <section aria-labelledby="saved-bundles" className="flex flex-col gap-3">
      <header className="flex items-baseline gap-2">
        <h2 id="saved-bundles" className="text-sm font-semibold uppercase tracking-wide text-slate-300">
          Saved Bundles
        </h2>
        {data && <span className="text-sm tabular-nums text-slate-500">{data.length}</span>}
      </header>
      {isPending && <p className="text-slate-400">Loading</p>}
      {error && <p className="text-red-400">Backend unavailable</p>}
      {data?.length === 0 && (
        <p className="rounded-lg border border-dashed border-slate-800 px-4 py-6 text-center text-slate-400">
          No Bundles yet. Use New Bundle to share your first files.
        </p>
      )}
      {data && data.length > 0 && (
        <ul className="flex flex-col divide-y divide-slate-800 rounded-lg border border-slate-800">
          {data.map((bundle) => (
            <li key={bundle.id} className="flex items-center first:rounded-t-lg last:rounded-b-lg hover:bg-slate-900">
              <Link
                to="/files/$id"
                params={{ id: bundle.id }}
                title={bundle.name}
                className="flex min-h-11 min-w-0 flex-1 flex-col gap-1 py-3 pl-4 md:flex-row md:items-center md:gap-x-4"
              >
                <span className="min-w-0 truncate font-medium md:flex-1">{bundle.name}</span>
                <span className="flex flex-wrap gap-x-4 text-sm tabular-nums text-slate-400">
                  <span>
                    {bundle.fileCount} {bundle.fileCount === 1 ? "file" : "files"}
                  </span>
                  <span>{formatSize(bundle.totalSize)}</span>
                  <time dateTime={bundle.createdAt} className="text-slate-500">
                    {new Date(bundle.createdAt).toLocaleString()}
                  </time>
                </span>
              </Link>
              <div className="px-2">
                <BundleMenu id={bundle.id} name={bundle.name} />
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

export function Files() {
  const [creating, setCreating] = useState(false);

  return (
    <div className="flex min-w-0 max-w-3xl flex-col gap-6">
      <header className="flex items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold">Files</h1>
        <button
          type="button"
          onClick={() => setCreating(true)}
          className="inline-flex items-center gap-1.5 min-h-11 rounded-md bg-sky-600 px-4 font-medium text-white hover:bg-sky-500"
        >
          <Plus className="h-4 w-4" aria-hidden />
          New Bundle
        </button>
      </header>
      <BundleList />
      {creating && <NewBundleDialog onClose={() => setCreating(false)} />}
    </div>
  );
}
