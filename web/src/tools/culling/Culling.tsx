import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { ScanSearch } from "lucide-react";

import { listClusters, scanIncoming } from "@/api/sdk.gen";
import { clusterStatus, clusterStatusClass } from "@/tools/culling/lib/clusterStatus";
import { PhotoImage } from "@/tools/culling/PhotoImage";
import { clustersKey } from "@/tools/culling/lib/queryKeys";
import { scanSummary } from "@/tools/culling/lib/scanSummary";

function ScanButton() {
  const queryClient = useQueryClient();
  const scan = useMutation({
    mutationFn: async () => {
      const { data } = await scanIncoming({ throwOnError: true });
      return data;
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: clustersKey }),
  });

  return (
    <div className="flex min-w-0 flex-col gap-2">
      <button
        type="button"
        disabled={scan.isPending}
        onClick={() => scan.mutate()}
        className="inline-flex min-h-11 w-fit items-center gap-1.5 rounded-md bg-sky-600 px-4 font-medium text-white hover:bg-sky-500 disabled:opacity-60"
      >
        <ScanSearch className="h-4 w-4" aria-hidden />
        {scan.isPending ? "Scanning" : "Scan"}
      </button>
      {scan.data && (
        <div role="status" className="flex min-w-0 flex-col gap-1 text-sm text-slate-300">
          <p>{scanSummary(scan.data)}</p>
          {scan.data.unreadable.length > 0 && (
            <ul className="flex flex-col gap-1 text-red-400">
              {scan.data.unreadable.map((file) => (
                <li key={file.path} className="min-w-0 truncate" title={`${file.path}: ${file.error}`}>
                  {file.path}: {file.error}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
      {scan.error && (
        <p role="alert" className="text-sm text-red-400">
          Scan failed
        </p>
      )}
    </div>
  );
}

function ClusterList() {
  const { data, error, isPending } = useQuery({
    queryKey: clustersKey,
    queryFn: async () => {
      const { data } = await listClusters({ throwOnError: true });
      return data.clusters;
    },
  });

  if (isPending) return <p className="text-slate-400">Loading</p>;
  if (error) return <p className="text-red-400">Backend unavailable</p>;
  if (data.length === 0) {
    return (
      <p className="rounded-lg border border-dashed border-slate-700 p-6 text-slate-400">
        No Clusters yet. Drop photos into the culling/incoming directory of the data volume, then press Scan.
      </p>
    );
  }
  return (
    <ul className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
      {data.map((cluster) => (
        <li key={cluster.id} className="min-w-0">
          <Link
            to="/culling/$id"
            params={{ id: cluster.id }}
            className="flex min-h-11 min-w-0 flex-col overflow-hidden rounded-lg border border-slate-800 hover:bg-slate-900"
          >
            <PhotoImage kind="thumbnail" path={cluster.firstPhoto} className="aspect-[3/2] w-full" />
            <span className="flex min-w-0 flex-col gap-1 p-3">
              <span className="flex min-w-0 items-baseline justify-between gap-2">
                <span className={`shrink-0 text-sm font-medium ${clusterStatusClass(cluster)}`}>
                  {clusterStatus(cluster)}
                </span>
                <span className="shrink-0 text-sm tabular-nums text-slate-400">
                  {cluster.photoCount} {cluster.photoCount === 1 ? "Photo" : "Photos"}
                </span>
              </span>
              <time dateTime={cluster.startedAt} className="truncate text-sm text-slate-500">
                {new Date(cluster.startedAt).toLocaleString()}
              </time>
            </span>
          </Link>
        </li>
      ))}
    </ul>
  );
}

export function Culling() {
  return (
    <div className="flex min-w-0 flex-col gap-6">
      <h1 className="text-2xl font-semibold">Culling</h1>
      <ScanButton />
      <ClusterList />
    </div>
  );
}
