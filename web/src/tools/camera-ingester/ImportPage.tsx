import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";

import { getImport, relabelImport } from "@/api/sdk.gen";
import { textLinkClass } from "@/lib/classes";
import { NotFound } from "@/pages/NotFound";
import { CameraSelect, unlabelled, useCameras } from "@/tools/camera-ingester/CamerasPanel";
import { ManageImport } from "@/tools/camera-ingester/ManageImport";
import { StatusBadge } from "@/tools/camera-ingester/ImportSummary";
import { importsKey } from "@/tools/camera-ingester/lib/queryKeys";
import { countsLabel } from "@/tools/camera-ingester/lib/summary";
import { formatSize } from "@/tools/files/lib/size";

export function ImportPage() {
  const { id } = useParams({ from: "/camera-ingester/$id" });
  const queryClient = useQueryClient();
  const { data: cameras = [] } = useCameras();
  const relabel = useMutation({
    mutationFn: async (cameraId: string) => {
      await relabelImport({ path: { id }, body: { cameraId: cameraId || null }, throwOnError: true });
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: importsKey }),
  });
  const { data, error, isPending } = useQuery({
    queryKey: [...importsKey, id],
    retry: false,
    queryFn: async () => {
      const { data, response } = await getImport({ path: { id } });
      if (response?.status === 404) return null;
      if (!data) throw new Error("backend unavailable");
      return data;
    },
  });

  if (isPending) return <p className="text-slate-400">Loading</p>;
  if (error) return <p className="text-red-400">Backend unavailable</p>;
  if (data === null) return <NotFound />;

  return (
    <div className="flex min-w-0 max-w-3xl flex-col gap-4">
      <a href="/camera-ingester" className={textLinkClass}>
        All Imports
      </a>
      <h1 title={data.directory} className="min-w-0 break-words text-2xl font-semibold">
        {data.name}
      </h1>
      <div className="flex flex-wrap items-center gap-3">
        <StatusBadge status={data.status} />
        <time dateTime={data.createdAt} className="text-sm text-slate-500">
          {new Date(data.createdAt).toLocaleString()}
        </time>
      </div>
      {data.status === "complete" && (
        <p role="status" className="rounded-lg border border-emerald-800 bg-emerald-900/30 px-4 py-3 text-emerald-300">
          Every Media is verified. It is safe to format the card.
        </p>
      )}
      <ManageImport imp={data} />
      <dl className="flex flex-col divide-y divide-slate-800 rounded-lg border border-slate-800 text-sm">
        <div className="flex flex-col gap-1 px-4 py-3 md:flex-row md:items-center md:gap-4">
          <dt className="text-slate-400 md:w-32">
            <label htmlFor="import-camera">Camera</label>
          </dt>
          <dd className="flex min-w-0 flex-1 flex-col gap-1">
            {data.status === "complete" ? (
              <CameraSelect
                id="import-camera"
                value={data.cameraId ?? unlabelled}
                cameras={cameras}
                onChange={(cameraId) => relabel.mutate(cameraId)}
              />
            ) : (
              <span>{data.cameraName ?? "Unlabelled"}</span>
            )}
            {relabel.isError && <span className="text-red-400">Could not relabel the Import</span>}
          </dd>
        </div>
        <div className="flex flex-col gap-1 px-4 py-3 md:flex-row md:gap-4">
          <dt className="text-slate-400 md:w-32">Imported</dt>
          <dd className="tabular-nums">
            {data.mediaCount} Media · {formatSize(data.totalSize)}
          </dd>
        </div>
        <div className="flex flex-col gap-1 px-4 py-3 md:flex-row md:gap-4">
          <dt className="text-slate-400 md:w-32">By type</dt>
          <dd className="min-w-0 break-words tabular-nums">{countsLabel(data.byType) || "None"}</dd>
        </div>
        <div className="flex flex-col gap-1 px-4 py-3 md:flex-row md:gap-4">
          <dt className="text-slate-400 md:w-32">Ignored</dt>
          <dd className="min-w-0 break-words tabular-nums">{countsLabel(data.ignored) || "None"}</dd>
        </div>
        {data.skippedCount > 0 && (
          <div className="flex flex-col gap-1 px-4 py-3 md:flex-row md:gap-4">
            <dt className="text-slate-400 md:w-32">Already stored</dt>
            <dd className="min-w-0 break-words text-slate-300">
              <ul>
                {data.skipped.map((f) => (
                  <li key={f.path}>{f.path}</li>
                ))}
              </ul>
            </dd>
          </div>
        )}
        {data.failedCount > 0 && (
          <div className="flex flex-col gap-1 px-4 py-3 md:flex-row md:gap-4">
            <dt className="text-slate-400 md:w-32">Failed</dt>
            <dd className="min-w-0 break-words text-red-400">
              <ul>
                {data.failed.map((f) => (
                  <li key={f.path}>
                    {f.path}: {f.reason}
                  </li>
                ))}
              </ul>
            </dd>
          </div>
        )}
      </dl>
    </div>
  );
}
