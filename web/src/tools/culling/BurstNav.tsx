import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { ChevronLeft, ChevronRight } from "lucide-react";

import { listBursts } from "@/api/sdk.gen";
import { burstsKey } from "@/tools/culling/lib/queryKeys";

const buttonClass =
  "inline-flex min-h-11 min-w-11 items-center justify-center gap-1 rounded-md border border-slate-600 px-3 font-medium text-slate-200 hover:bg-slate-800 disabled:opacity-40 disabled:hover:bg-transparent";

export function useBurstCount() {
  return useQuery({
    queryKey: burstsKey,
    queryFn: async () => {
      const { data } = await listBursts({ throwOnError: true });
      return data.bursts;
    },
  }).data?.length;
}

export function useGoToBurst() {
  const navigate = useNavigate();
  return (number: number) => navigate({ to: "/culling/review/$number", params: { number: String(number) }, search: {} });
}

export function BurstNav({ number, total, onPrevious, onNext }: { number: number; total?: number; onPrevious: () => void; onNext: () => void }) {
  return (
    <nav aria-label="Burst navigation" className="flex min-w-0 items-center justify-between gap-2">
      <button type="button" onClick={onPrevious} disabled={number <= 1} className={buttonClass}>
        <ChevronLeft className="h-4 w-4" aria-hidden />
        Previous
      </button>
      <p className="min-w-0 truncate text-sm text-slate-300">{total ? `Burst ${number} of ${total}` : `Burst ${number}`}</p>
      <button type="button" onClick={onNext} disabled={total !== undefined && number >= total} className={buttonClass}>
        Next
        <ChevronRight className="h-4 w-4" aria-hidden />
      </button>
    </nav>
  );
}
