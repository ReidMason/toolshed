import { useQuery } from "@tanstack/react-query";

import { listClusters } from "@/api/sdk.gen";

export function Culling() {
  const { data, isPending } = useQuery({
    queryKey: ["culling", "clusters"],
    queryFn: async () => {
      const { data } = await listClusters({ throwOnError: true });
      return data.clusters;
    },
  });

  return (
    <div className="flex min-w-0 flex-col gap-4">
      <h1 className="text-2xl font-semibold">Culling</h1>
      {!isPending && data?.length === 0 && (
        <p className="rounded-lg border border-dashed border-slate-700 p-6 text-slate-400">
          No Clusters yet. Drop photos into the culling/incoming directory of the data volume.
        </p>
      )}
    </div>
  );
}
