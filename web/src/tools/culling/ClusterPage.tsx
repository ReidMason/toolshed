import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";

import { getCluster, markClusterDone } from "@/api/sdk.gen";
import { textLinkClass } from "@/lib/classes";
import { NotFound } from "@/pages/NotFound";
import { PickButton } from "@/tools/culling/PickButton";
import { clusterStatus } from "@/tools/culling/lib/clusterStatus";
import { clustersKey } from "@/tools/culling/lib/queryKeys";

export function ClusterPage() {
  const { id } = useParams({ from: "/culling/$id" });
  const queryClient = useQueryClient();
  const markDone = useMutation({
    mutationFn: async () => {
      await markClusterDone({ path: { id }, throwOnError: true });
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: clustersKey }),
  });
  const { data, error, isPending } = useQuery({
    queryKey: ["culling", "clusters", id],
    queryFn: async () => {
      const { data, response } = await getCluster({ path: { id } });
      if (response?.status === 404) return null;
      if (!data) throw new Error("Backend unavailable");
      return data;
    },
  });

  if (isPending) return <p className="text-slate-400">Loading</p>;
  if (error) return <p className="text-red-400">Backend unavailable</p>;
  if (data === null) return <NotFound />;

  return (
    <div className="flex min-w-0 max-w-3xl flex-col gap-4">
      <Link to="/culling" className={textLinkClass}>
        Back to Clusters
      </Link>
      <h1 className="text-2xl font-semibold">
        {data.photoCount} {data.photoCount === 1 ? "Photo" : "Photos"}
      </h1>
      <div className="flex min-w-0 flex-wrap items-center gap-3">
        <span className={data.done ? "text-emerald-400" : "text-slate-400"}>{clusterStatus(data)}</span>
        {!data.done && (
          <button
            type="button"
            disabled={markDone.isPending}
            onClick={() => markDone.mutate()}
            className="inline-flex min-h-11 items-center rounded-md bg-sky-600 px-4 font-medium text-white hover:bg-sky-500 disabled:opacity-60"
          >
            Mark Done
          </button>
        )}
        {markDone.error && (
          <p role="alert" className="text-sm text-red-400">
            Could not mark Done
          </p>
        )}
      </div>
      <ul className="flex flex-col divide-y divide-slate-800 rounded-lg border border-slate-800">
        {data.photos.map((photo) => (
          <li key={photo.path} className="flex min-w-0 flex-col gap-1 px-4 py-3 md:flex-row md:items-center md:gap-x-4">
            <span title={photo.path} className="min-w-0 truncate font-medium md:flex-1">
              {photo.path}
            </span>
            {photo.companion && <span className="shrink-0 text-sm text-slate-400">+ JPEG</span>}
            <time dateTime={photo.capturedAt} className="shrink-0 text-sm text-slate-500">
              {new Date(photo.capturedAt).toLocaleString()}
            </time>
            <PickButton path={photo.path} picked={photo.picked} />
          </li>
        ))}
      </ul>
    </div>
  );
}
