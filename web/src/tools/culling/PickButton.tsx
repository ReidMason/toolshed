import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Check } from "lucide-react";

import { pickPhoto, unpickPhoto } from "@/api/sdk.gen";
import { clustersKey } from "@/tools/culling/lib/queryKeys";

export function PickButton({ path, picked }: { path: string; picked: boolean }) {
  const queryClient = useQueryClient();
  const toggle = useMutation({
    mutationFn: async () => {
      if (picked) await unpickPhoto({ query: { path }, throwOnError: true });
      else await pickPhoto({ body: { path }, throwOnError: true });
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: clustersKey }),
  });

  return (
    <div className="flex shrink-0 items-center gap-2">
      <button
        type="button"
        aria-pressed={picked}
        disabled={toggle.isPending}
        onClick={() => toggle.mutate()}
        className={`inline-flex min-h-11 items-center gap-1.5 rounded-md border px-4 font-medium disabled:opacity-60 ${
          picked
            ? "border-emerald-500 bg-emerald-600 text-white hover:bg-emerald-500"
            : "border-slate-600 text-slate-200 hover:bg-slate-800"
        }`}
      >
        {picked && <Check className="h-4 w-4" aria-hidden />}
        {picked ? "Picked" : "Pick"}
      </button>
      {toggle.error && (
        <span role="alert" className="text-sm text-red-400">
          Failed
        </span>
      )}
    </div>
  );
}
