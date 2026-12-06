import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { useState } from "react";

import { deleteBundle, getBundle, renameBundle } from "@/api/sdk.gen";
import { bundlesKey } from "@/tools/files/lib/queryKeys";
import { bundleZipUrl, fileDownloadUrl } from "@/tools/files/lib/downloadUrl";
import { formatSize } from "@/tools/files/lib/size";
import { NotFound } from "@/pages/NotFound";

function BundleActions({ id, name }: { id: string; name: string }) {
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState<string | null>(null);

  const rename = useMutation({
    mutationFn: async (newName: string) => {
      await renameBundle({ path: { id }, body: { name: newName }, throwOnError: true });
    },
    onSuccess: async () => {
      setDraft(null);
      await queryClient.invalidateQueries({ queryKey: bundlesKey });
    },
  });

  const remove = useMutation({
    mutationFn: async () => {
      await deleteBundle({ path: { id }, throwOnError: true });
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: bundlesKey });
      window.location.assign("/files");
    },
  });

  const confirmDelete = () => {
    if (window.confirm(`Delete "${name}" and all its Files? This cannot be undone.`)) remove.mutate();
  };

  return (
    <div className="flex flex-col gap-2">
      {draft === null ? (
        <div className="flex gap-4 text-sm">
          <button type="button" onClick={() => setDraft(name)} className="text-sky-400 hover:underline">
            Rename
          </button>
          <button type="button" onClick={confirmDelete} className="text-red-400 hover:underline">
            Delete
          </button>
        </div>
      ) : (
        <form
          className="flex gap-2"
          onSubmit={(event) => {
            event.preventDefault();
            rename.mutate(draft);
          }}
        >
          <input
            aria-label="Bundle name"
            value={draft}
            onChange={(event) => setDraft(event.target.value)}
            className="rounded border border-slate-700 bg-slate-900 px-2 py-1"
          />
          <button type="submit" disabled={draft.trim() === "" || rename.isPending} className="text-sky-400">
            Save
          </button>
          <button type="button" onClick={() => setDraft(null)} className="text-slate-400">
            Cancel
          </button>
        </form>
      )}
      {(rename.isError || remove.isError) && <p className="text-sm text-red-400">Something went wrong</p>}
    </div>
  );
}

export function BundlePage() {
  const { id } = useParams({ from: "/files/$id" });
  const { data, error, isPending } = useQuery({
    queryKey: [...bundlesKey, id],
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
      <div className="flex items-center gap-4">
        <h1 className="flex-1 text-2xl font-semibold">{data.name}</h1>
        <a href={bundleZipUrl(data.id)} className="rounded bg-sky-500 px-3 py-1.5 font-medium text-slate-950 hover:bg-sky-400">
          Download all
        </a>
      </div>
      <BundleActions key={data.name} id={data.id} name={data.name} />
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
