import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { useState } from "react";

import { deleteSnippet, getSnippet } from "@/api/sdk.gen";
import { NotFound } from "@/pages/NotFound";
import { snippetsKey } from "@/tools/snippets/lib/queryKeys";
import { snippetRawUrl } from "@/tools/snippets/lib/rawUrl";

export function SnippetPage() {
  const { id } = useParams({ from: "/snippets/$id" });
  const queryClient = useQueryClient();
  const [copied, setCopied] = useState(false);
  const { data, error, isPending } = useQuery({
    queryKey: [...snippetsKey, id],
    retry: false,
    queryFn: async () => {
      const { data, response } = await getSnippet({ path: { id } });
      if (response?.status === 404) return null;
      if (!data) throw new Error("backend unavailable");
      return data;
    },
  });

  const remove = useMutation({
    mutationFn: async () => {
      await deleteSnippet({ path: { id }, throwOnError: true });
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: snippetsKey });
      window.location.assign("/snippets");
    },
  });

  if (isPending) return <p className="text-slate-400">Loading</p>;
  if (error) return <p className="text-red-400">Backend unavailable</p>;
  if (data === null) return <NotFound />;

  const copy = async () => {
    await navigator.clipboard.writeText(data.content);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 2000);
  };

  const confirmDelete = () => {
    if (window.confirm(`Delete "${data.name}"? This cannot be undone.`)) remove.mutate();
  };

  return (
    <div className="flex max-w-3xl flex-col gap-4">
      <a href="/snippets" className="text-sm text-sky-400 hover:underline">
        All Snippets
      </a>
      <div className="flex items-center gap-4">
        <h1 className="flex-1 text-2xl font-semibold">{data.name}</h1>
        <button type="button" onClick={copy} className="rounded bg-sky-500 px-3 py-1.5 font-medium text-slate-950 hover:bg-sky-400">
          {copied ? "Copied" : "Copy"}
        </button>
        <a href={snippetRawUrl(data.id)} className="text-sky-400 hover:underline">
          Raw
        </a>
        <button type="button" onClick={confirmDelete} className="text-red-400 hover:underline">
          Delete
        </button>
      </div>
      {remove.isError && <p className="text-sm text-red-400">Something went wrong</p>}
      <pre className="overflow-x-auto whitespace-pre rounded-lg border border-slate-800 bg-slate-950 p-4 font-mono text-sm">
        {data.content}
      </pre>
    </div>
  );
}
