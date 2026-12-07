import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { EllipsisVertical, Pencil, Plus, Trash2 } from "lucide-react";
import { useEffect, useRef, useState } from "react";

import { deleteSnippet, listSnippets, renameSnippet } from "@/api/sdk.gen";
import { blankNameMessage, ChangeError } from "@/tools/snippets/lib/changeError";
import { snippetsKey } from "@/tools/snippets/lib/queryKeys";

function SnippetMenu({ id, name }: { id: string; name: string }) {
  const queryClient = useQueryClient();
  const [open, setOpen] = useState(false);
  const [blank, setBlank] = useState(false);
  const ref = useRef<HTMLDivElement>(null);

  const remove = useMutation({
    mutationFn: async () => {
      const { error, response } = await deleteSnippet({ path: { id } });
      if (error !== undefined || !response?.ok) throw new ChangeError(response?.status);
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: snippetsKey }),
  });

  const rename = useMutation({
    mutationFn: async (newName: string) => {
      const { error, response } = await renameSnippet({ path: { id }, body: { name: newName } });
      if (error !== undefined || !response?.ok) throw new ChangeError(response?.status);
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: snippetsKey }),
  });

  useEffect(() => {
    if (!open) return;
    const onPointerDown = (event: PointerEvent) => {
      if (!ref.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  const failure = blank ? blankNameMessage : (rename.error ?? remove.error)?.message;

  const confirmDelete = () => {
    setOpen(false);
    setBlank(false);
    if (window.confirm(`Delete "${name}"? This cannot be undone.`)) remove.mutate();
  };

  const promptRename = () => {
    setOpen(false);
    const newName = window.prompt("Rename Snippet", name)?.trim();
    if (newName === undefined) return;
    setBlank(newName === "");
    if (newName !== "" && newName !== name) rename.mutate(newName);
  };

  return (
    <div ref={ref} className="relative">
      <button
        type="button"
        aria-label={`Actions for ${name}`}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((value) => !value)}
        className="flex h-11 w-11 items-center justify-center rounded text-slate-400 hover:bg-slate-800 hover:text-slate-200"
      >
        <EllipsisVertical className="h-4 w-4" aria-hidden />
      </button>
      {failure && !open && (
        <p role="alert" className="absolute right-0 top-full z-10 mt-1 w-56 rounded-md border border-red-900 bg-slate-900 p-2 text-sm text-red-400">
          {failure}
        </p>
      )}
      {open && (
        <div
          role="menu"
          className="absolute right-0 z-10 mt-1 w-36 overflow-hidden rounded-md border border-slate-700 bg-slate-900 shadow-lg"
        >
          <button
            type="button"
            role="menuitem"
            onClick={promptRename}
            className="flex w-full items-center gap-2 min-h-11 px-3 py-2 text-left text-sm hover:bg-slate-800"
          >
            <Pencil className="h-4 w-4" aria-hidden />
            Rename
          </button>
          <button
            type="button"
            role="menuitem"
            onClick={confirmDelete}
            className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-red-400 hover:bg-slate-800"
          >
            <Trash2 className="h-4 w-4" aria-hidden />
            Delete
          </button>
        </div>
      )}
    </div>
  );
}

function SnippetList() {
  const { data, error, isPending } = useQuery({
    queryKey: snippetsKey,
    queryFn: async () => {
      const { data } = await listSnippets({ throwOnError: true });
      return data;
    },
  });

  return (
    <section aria-labelledby="saved-snippets" className="flex flex-col gap-3">
      <header className="flex items-baseline gap-2">
        <h2 id="saved-snippets" className="text-sm font-semibold uppercase tracking-wide text-slate-300">
          Saved Snippets
        </h2>
        {data && <span className="text-sm tabular-nums text-slate-500">{data.length}</span>}
      </header>
      {isPending && <p className="text-slate-400">Loading</p>}
      {error && <p className="text-red-400">Backend unavailable</p>}
      {data?.length === 0 && (
        <p className="rounded-lg border border-dashed border-slate-800 px-4 py-6 text-center text-slate-400">
          No Snippets yet. Use New Snippet to save your first Snippet.
        </p>
      )}
      {data && data.length > 0 && (
        <ul className="flex flex-col divide-y divide-slate-800 rounded-lg border border-slate-800">
          {data.map((snippet) => (
            <li key={snippet.id} className="flex min-w-0 items-center first:rounded-t-lg last:rounded-b-lg hover:bg-slate-900">
              <Link
                to="/snippets/$id"
                params={{ id: snippet.id }}
                className="flex min-h-11 min-w-0 flex-1 flex-col gap-1 py-3 pl-4 md:flex-row md:items-center md:gap-x-4"
              >
                <span title={snippet.name} className="truncate font-medium">
                  {snippet.name}
                </span>
                <span className="min-w-0 truncate font-mono md:flex-1 text-sm text-slate-400">{snippet.preview}</span>
                <time dateTime={snippet.createdAt} className="shrink-0 text-sm text-slate-500">
                  {new Date(snippet.createdAt).toLocaleString()}
                </time>
              </Link>
              <div className="px-2">
                <SnippetMenu id={snippet.id} name={snippet.name} />
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

export function Snippets() {
  return (
    <div className="flex min-w-0 max-w-3xl flex-col gap-6">
      <header className="flex items-center justify-between gap-3">
        <h1 className="text-2xl font-semibold">Snippets</h1>
        <Link
          to="/snippets/new"
          className="inline-flex min-h-11 shrink-0 items-center gap-1.5 rounded-md bg-sky-600 px-4 py-1.5 font-medium text-white hover:bg-sky-500"
        >
          <Plus className="h-4 w-4" aria-hidden />
          New snippet
        </Link>
      </header>
      <SnippetList />
    </div>
  );
}
