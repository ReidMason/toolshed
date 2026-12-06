import { useQuery } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";

import { getBundle } from "@/api/sdk.gen";
import { fileDownloadUrl } from "@/tools/files/lib/downloadUrl";
import { formatSize } from "@/tools/files/lib/size";
import { NotFound } from "@/pages/NotFound";

export function BundlePage() {
  const { id } = useParams({ from: "/files/$id" });
  const { data, error, isPending } = useQuery({
    queryKey: ["files", "bundles", id],
    retry: false,
    queryFn: async () => {
      const { data, response } = await getBundle({ path: { id } });
      if (response?.status === 404) return null;
      if (!data) throw new Error("backend unavailable");
      return data;
    },
  });

  if (isPending) return <p className="text-slate-400">Loading</p>;
  if (error) return <p className="text-red-400">Backend unavailable</p>;
  if (data === null) return <NotFound />;

  return (
    <div className="flex max-w-3xl flex-col gap-4">
      <a href="/files" className="text-sm text-sky-400 hover:underline">
        All Bundles
      </a>
      <h1 className="text-2xl font-semibold">{data.name}</h1>
      <ul className="flex flex-col divide-y divide-slate-800 rounded-lg border border-slate-800">
        {data.files.map((file) => (
          <li key={file.path} className="flex items-center gap-4 px-4 py-2">
            <span className="flex-1 truncate">{file.path}</span>
            <span className="text-sm text-slate-400">{formatSize(file.size)}</span>
            <a href={fileDownloadUrl(data.id, file.path)} className="text-sky-400 hover:underline">
              Download
            </a>
          </li>
        ))}
      </ul>
    </div>
  );
}
