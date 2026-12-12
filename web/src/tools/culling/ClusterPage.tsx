import { useQuery } from "@tanstack/react-query";
import { Link, useParams, useSearch } from "@tanstack/react-router";

import { getCluster } from "@/api/sdk.gen";
import { textLinkClass } from "@/lib/classes";
import { NotFound } from "@/pages/NotFound";
import { PhotoImage } from "@/tools/culling/PhotoImage";
import { photoImageUrl } from "@/tools/culling/lib/photoImageUrl";

export function ClusterPage() {
  const { id } = useParams({ from: "/culling/$id" });
  const { photo: openPath } = useSearch({ from: "/culling/$id" });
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
      <ul className="grid grid-cols-1 gap-4 md:grid-cols-2">
        {data.photos.map((photo) => (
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
          </li>
        ))}
      </ul>
    </div>
  );
}
