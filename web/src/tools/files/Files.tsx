import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Plus } from "lucide-react";
import { useState } from "react";

import { listBundles } from "@/api/sdk.gen";
import { NewBundleDialog } from "@/tools/files/NewBundleDialog";
import { bundlesKey } from "@/tools/files/lib/queryKeys";
import { formatSize } from "@/tools/files/lib/size";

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
        <ul className="flex flex-col divide-y divide-slate-800 overflow-hidden rounded-lg border border-slate-800">
          {data.map((bundle) => (
            <li key={bundle.id}>
              <Link
                to="/files/$id"
                params={{ id: bundle.id }}
                className="flex flex-wrap items-center gap-x-4 px-4 py-3 hover:bg-slate-900"
              >
                <span className="flex-1 font-medium">{bundle.name}</span>
                <span className="text-sm tabular-nums text-slate-400">
                  {bundle.fileCount} {bundle.fileCount === 1 ? "file" : "files"}
                </span>
                <span className="w-20 text-right text-sm tabular-nums text-slate-400">
                  {formatSize(bundle.totalSize)}
                </span>
                <time dateTime={bundle.createdAt} className="text-sm text-slate-500">
                  {new Date(bundle.createdAt).toLocaleString()}
                </time>
              </Link>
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
    <div className="flex max-w-3xl flex-col gap-6">
      <header className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Files</h1>
        <button
          type="button"
          onClick={() => setCreating(true)}
          className="inline-flex items-center gap-1.5 rounded-md bg-sky-600 px-4 py-1.5 font-medium text-white hover:bg-sky-500"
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
