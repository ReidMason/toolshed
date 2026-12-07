import { useMutation } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { createSnippet } from "@/api/sdk.gen";
import { randomName } from "@/lib/randomName";
import { saveErrorMessage } from "@/tools/snippets/lib/saveError";

class SaveError extends Error {
  constructor(readonly status: number | undefined) {
    super(saveErrorMessage(status));
  }
}

export function NewSnippet() {
  const navigate = useNavigate();
  const [name, setName] = useState(randomName);
  const [content, setContent] = useState("");

  const save = useMutation({
    mutationFn: async () => {
      const { data, response } = await createSnippet({ body: { name, content } });
      if (!data) throw new SaveError(response?.status);
      return data;
    },
    onSuccess: (snippet) => navigate({ to: "/snippets/$id", params: { id: snippet.id } }),
  });

  return (
    <form
      className="flex min-w-0 max-w-3xl flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <h1 className="text-2xl font-semibold">New Snippet</h1>
      <label className="flex flex-col gap-1 text-sm">
        <span className="text-slate-400">Name</span>
        <input
          value={name}
          onChange={(event) => setName(event.target.value)}
          className="min-h-11 rounded-md border border-slate-700 bg-slate-950 px-3 py-1.5 text-slate-100 focus:border-sky-400 focus:outline-none"
        />
      </label>
      <label className="flex flex-col gap-1 text-sm">
        <span className="text-slate-400">Text</span>
        <textarea
          value={content}
          onChange={(event) => setContent(event.target.value)}
          rows={16}
          spellCheck={false}
          className="rounded-md border border-slate-700 bg-slate-950 px-3 py-2 font-mono text-slate-100 focus:border-sky-400 focus:outline-none"
        />
      </label>
      {save.error && <p className="text-red-400">{save.error instanceof SaveError ? save.error.message : "Save failed."}</p>}
      <div>
        <button
          type="submit"
          disabled={save.isPending}
          className="min-h-11 rounded-md bg-sky-600 px-5 py-1.5 font-medium text-white hover:bg-sky-500 disabled:opacity-50"
        >
          {save.isPending ? "Saving" : "Save Snippet"}
        </button>
      </div>
    </form>
  );
}
