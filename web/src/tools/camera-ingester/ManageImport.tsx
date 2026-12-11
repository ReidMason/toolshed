import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { deleteImport, renameImport } from "@/api/sdk.gen";
import type { Import } from "@/api/types.gen";
import { textLinkClass } from "@/lib/classes";
import { importsKey } from "@/tools/camera-ingester/lib/queryKeys";

function failureMessage(status: number | undefined): string {
  if (status === 409) return "This Import is still active and cannot be deleted.";
  if (status === 404) return "This Import no longer exists.";
  if (status === 400) return "Enter a name for the Import.";
  return "Something went wrong.";
}

class ChangeError extends Error {
  constructor(status: number | undefined) {
    super(failureMessage(status));
  }
}

function RenameImport({ id, name }: { id: string; name: string }) {
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState<string | null>(null);

  const rename = useMutation({
    mutationFn: async (newName: string) => {
      const { error, response } = await renameImport({ path: { id }, body: { name: newName } });
      if (error !== undefined || !response?.ok) throw new ChangeError(response?.status);
    },
    onSuccess: async () => {
      setDraft(null);
      await queryClient.invalidateQueries({ queryKey: importsKey });
    },
  });

  if (draft === null) {
    return (
      <button type="button" onClick={() => setDraft(name)} className={textLinkClass}>
        Rename
      </button>
    );
  }
  return (
    <form
      className="flex flex-wrap gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        rename.mutate(draft);
      }}
    >
      <input
        aria-label="Import name"
        value={draft}
        onChange={(event) => setDraft(event.target.value)}
        className="min-h-11 min-w-0 flex-1 rounded border border-slate-700 bg-slate-900 px-2"
      />
      <button type="submit" disabled={rename.isPending} className="min-h-11 px-2 text-sky-400">
        Save
      </button>
      <button type="button" onClick={() => setDraft(null)} className="min-h-11 px-2 text-slate-400">
        Cancel
      </button>
      {rename.error && <p className="w-full text-sm text-red-400">{rename.error.message}</p>}
    </form>
  );
}

export function ManageImport({ imp }: { imp: Import }) {
  const queryClient = useQueryClient();
  const active = imp.status !== "complete";

  const remove = useMutation({
    mutationFn: async () => {
      const { error, response } = await deleteImport({ path: { id: imp.id } });
      if (error !== undefined || !response?.ok) throw new ChangeError(response?.status);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: importsKey });
      window.location.assign("/camera-ingester");
    },
  });

  const confirmDelete = () => {
    if (window.confirm(`Delete "${imp.name}" and its stored Media? This cannot be undone.`)) remove.mutate();
  };

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center gap-2">
        <RenameImport key={imp.name} id={imp.id} name={imp.name} />
        <button
          type="button"
          disabled={active}
          title={active ? "An active Import cannot be deleted" : undefined}
          onClick={confirmDelete}
          className="min-h-11 px-3 text-red-400 hover:underline disabled:opacity-50 disabled:hover:no-underline"
        >
          Delete
        </button>
      </div>
      {remove.error && <p className="text-sm text-red-400">{remove.error.message}</p>}
    </div>
  );
}
