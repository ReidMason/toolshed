import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate, useParams } from "@tanstack/react-router";
import { useState } from "react";

import { deleteSnippet, getSnippet, renameSnippet } from "@/api/sdk.gen";
import { NotFound } from "@/pages/NotFound";
import { blankNameMessage, ChangeError } from "@/tools/snippets/lib/changeError";
import { snippetsKey } from "@/tools/snippets/lib/queryKeys";
import { snippetRawUrl } from "@/tools/snippets/lib/rawUrl";

function RenameSnippet({ id, name }: { id: string; name: string }) {
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState<string | null>(null);
  const [blank, setBlank] = useState(false);

  const rename = useMutation({
    mutationFn: async (newName: string) => {
      const { error, response } = await renameSnippet({ path: { id }, body: { name: newName } });
      if (error !== undefined || !response?.ok) throw new ChangeError(response?.status);
    },
    onSuccess: async () => {
      setDraft(null);
      setBlank(false);
      await queryClient.invalidateQueries({ queryKey: snippetsKey });
    },
  });

  if (draft === null) {
    return (
      <button type="button" onClick={() => setDraft(name)} className="w-fit text-sm text-sky-400 hover:underline">
        Rename
      </button>
    );
  }
  return (
    <form
      className="flex flex-wrap gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        setBlank(draft.trim() === "");
        if (draft.trim() !== "") rename.mutate(draft);
      }}
    >
      <input
        aria-label="Snippet name"
        value={draft}
        onChange={(event) => setDraft(event.target.value)}
        className="rounded border border-slate-700 bg-slate-900 px-2 py-1"
      />
      <button type="submit" disabled={rename.isPending} className="text-sky-400">
        Save
      </button>
      <button type="button" onClick={() => setDraft(null)} className="text-slate-400">
        Cancel
      </button>
      {blank && <p className="text-sm text-red-400">{blankNameMessage}</p>}
      {!blank && rename.error && <p className="text-sm text-red-400">{rename.error.message}</p>}
    </form>
  );
}

export function SnippetPage() {
  const { id } = useParams({ from: "/snippets/$id" });
  const queryClient = useQueryClient();
  const navigate = useNavigate();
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
      const { error, response } = await deleteSnippet({ path: { id } });
      if (error !== undefined || !response?.ok) throw new ChangeError(response?.status);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: snippetsKey });
      await navigate({ to: "/snippets" });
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
      <Link to="/snippets" className="text-sm text-sky-400 hover:underline">
        All Snippets
      </Link>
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
      {remove.error && <p className="text-sm text-red-400">{remove.error.message}</p>}
      <RenameSnippet key={data.name} id={data.id} name={data.name} />
      <pre className="overflow-x-auto whitespace-pre rounded-lg border border-slate-800 bg-slate-950 p-4 font-mono text-sm">
        {data.content}
      </pre>
    </div>
  );
}
