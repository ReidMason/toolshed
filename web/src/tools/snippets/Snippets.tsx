import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Plus } from "lucide-react";

import { listSnippets } from "@/api/sdk.gen";
import { snippetsKey } from "@/tools/snippets/lib/queryKeys";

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
          No Snippets yet. Use New Snippet to share your first text.
        </p>
      )}
      {data && data.length > 0 && (
        <ul className="flex flex-col divide-y divide-slate-800 rounded-lg border border-slate-800">
          {data.map((snippet) => (
            <li key={snippet.id} className="first:rounded-t-lg last:rounded-b-lg hover:bg-slate-900">
              <Link
                to="/snippets/$id"
                params={{ id: snippet.id }}
                className="flex flex-wrap items-center gap-x-4 gap-y-1 px-4 py-3"
              >
                <span className="font-medium">{snippet.name}</span>
                <span className="min-w-0 flex-1 truncate font-mono text-sm text-slate-400">{snippet.preview}</span>
                <time dateTime={snippet.createdAt} className="text-sm text-slate-500">
                  {new Date(snippet.createdAt).toLocaleString()}
                </time>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

export function Snippets() {
  return (
    <div className="flex max-w-3xl flex-col gap-6">
      <header className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Snippets</h1>
        <Link
          to="/snippets/new"
          className="inline-flex items-center gap-1.5 rounded-md bg-sky-600 px-4 py-1.5 font-medium text-white hover:bg-sky-500"
        >
          <Plus className="h-4 w-4" aria-hidden />
          New snippet
        </Link>
      </header>
      <SnippetList />
    </div>
  );
}
