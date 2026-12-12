import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams, useSearch } from "@tanstack/react-router";
import { useState } from "react";

import { getCluster, markClusterDone } from "@/api/sdk.gen";
import { textLinkClass } from "@/lib/classes";
import { NotFound } from "@/pages/NotFound";
import { PhotoImage } from "@/tools/culling/PhotoImage";
import { PickButton } from "@/tools/culling/PickButton";
import { burstSegments } from "@/tools/culling/lib/burstSegments";
import { clusterStatus } from "@/tools/culling/lib/clusterStatus";
import { photoImageUrl } from "@/tools/culling/lib/photoImageUrl";
import { clustersKey } from "@/tools/culling/lib/queryKeys";

export function ClusterPage() {
  const [showBursts, setShowBursts] = useState(false);
  const { id } = useParams({ from: "/culling/$id" });
  const { photo: openPath } = useSearch({ from: "/culling/$id" });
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

  const openIndex = data.photos.findIndex((photo) => photo.path === openPath);
  if (openIndex >= 0) {
    const open = data.photos[openIndex];
    const previous = data.photos[openIndex - 1];
    const next = data.photos[openIndex + 1];
    return (
      <div className="flex min-w-0 max-w-5xl flex-col gap-4">
        <Link to="/culling/$id" params={{ id }} search={{}} className={textLinkClass}>
          Back to Cluster
        </Link>
        <h1 title={open.path} className="min-w-0 truncate text-xl font-semibold">
          {open.path}
        </h1>
        <PhotoImage kind="preview" path={open.path} className="h-auto max-h-[80vh] w-full" />
        <div className="flex min-w-0 flex-wrap items-center gap-x-4">
          {previous && (
            <Link to="/culling/$id" params={{ id }} search={{ photo: previous.path }} className={textLinkClass}>
              Previous
            </Link>
          )}
          {next && (
            <Link to="/culling/$id" params={{ id }} search={{ photo: next.path }} className={textLinkClass}>
              Next
            </Link>
          )}
          <a href={photoImageUrl("preview", open.path)} target="_blank" rel="noreferrer" className={textLinkClass}>
            Open full size
          </a>
          <PickButton path={open.path} picked={open.picked} />
        </div>
      </div>
    );
  }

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
      {data.photos.some((photo) => photo.burst > 0) && (
        <button
          type="button"
          aria-pressed={showBursts}
          onClick={() => setShowBursts((on) => !on)}
          className={`inline-flex min-h-11 w-fit items-center rounded-md border px-4 font-medium ${showBursts ? "border-sky-500 bg-sky-950 text-sky-200" : "border-slate-700 text-slate-300 hover:bg-slate-900"}`}
        >
          Burst dividers
        </button>
      )}
      {(showBursts ? burstSegments(data.photos) : [{ burst: 0, photos: data.photos }]).map((segment) => (
        <section key={segment.burst} className="flex min-w-0 flex-col gap-4">
          {showBursts && <h2 className="border-b border-slate-800 pb-1 text-sm font-medium text-slate-400">Burst {segment.burst + 1}</h2>}
          <ul className="grid grid-cols-1 gap-4 md:grid-cols-2">
            {segment.photos.map((photo) => (
              <li key={photo.path} className="min-w-0 overflow-hidden rounded-lg border border-slate-800">
                <Link to="/culling/$id" params={{ id }} search={{ photo: photo.path }} className="flex min-w-0 flex-col hover:bg-slate-900">
                  <PhotoImage kind="thumbnail" path={photo.path} className="aspect-[3/2] w-full" />
                  <span className="flex min-h-11 min-w-0 flex-col gap-1 px-4 py-3">
                    <span title={photo.path} className="min-w-0 truncate font-medium">
                      {photo.path}
                    </span>
                    <span className="flex min-w-0 gap-x-3 text-sm text-slate-500">
                      {photo.companion && <span className="shrink-0 text-slate-400">+ JPEG</span>}
                      <time dateTime={photo.capturedAt} className="min-w-0 truncate">
                        {new Date(photo.capturedAt).toLocaleString()}
                      </time>
                    </span>
                  </span>
                </Link>
                <div className="px-4 pb-3">
                  <PickButton path={photo.path} picked={photo.picked} />
                </div>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  );
}
