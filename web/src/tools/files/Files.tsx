import { useQuery } from "@tanstack/react-query";

import { getFilesStatus } from "@/api/sdk.gen";

export function Files() {
  const { data, error, isPending } = useQuery({
    queryKey: ["files", "status"],
    queryFn: async () => {
      const { data } = await getFilesStatus({ throwOnError: true });
      return data;
    },
  });

  return (
    <div className="flex max-w-2xl flex-col gap-2">
      <h1 className="text-2xl font-semibold">Files</h1>
      {isPending && <p className="text-slate-400">Loading</p>}
      {error && <p className="text-red-400">Backend unavailable</p>}
      {data && <p>Status: {data.status}</p>}
    </div>
  );
}
