import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Play, ScanSearch } from "lucide-react";

import { listBursts, scanIncoming } from "@/api/sdk.gen";
import { PhotoImage } from "@/tools/culling/PhotoImage";
import { firstUnreviewedNumber } from "@/tools/culling/lib/firstUnreviewed";
import { burstsKey } from "@/tools/culling/lib/queryKeys";
import { scanSummary } from "@/tools/culling/lib/scanSummary";

function ScanButton() {
  const queryClient = useQueryClient();
  const scan = useMutation({
    mutationFn: async () => {
      const { data } = await scanIncoming({ throwOnError: true });
      return data;
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: burstsKey }),
  });

  return (
    <div className="flex min-w-0 flex-col gap-2">
      <button
        type="button"
        disabled={scan.isPending}
        onClick={() => scan.mutate()}
        className="inline-flex min-h-11 w-fit items-center gap-1.5 rounded-md bg-sky-600 px-4 font-medium text-white hover:bg-sky-500 disabled:opacity-60"
      >
        <ScanSearch className="h-4 w-4" aria-hidden />
        {scan.isPending ? "Scanning" : "Scan"}
      </button>
      {scan.data && (
        <div role="status" className="flex min-w-0 flex-col gap-1 text-sm text-slate-300">
          <p>{scanSummary(scan.data)}</p>
          {scan.data.unreadable.length > 0 && (
            <ul className="flex flex-col gap-1 text-red-400">
              {scan.data.unreadable.map((file) => (
                <li key={file.path} className="min-w-0 truncate" title={`${file.path}: ${file.error}`}>
                  {file.path}: {file.error}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
      {scan.error && (
        <p role="alert" className="text-sm text-red-400">
          Scan failed
        </p>
      )}
    </div>
  );
}

function BurstList() {
  const { data, error, isPending } = useQuery({
    queryKey: burstsKey,
    queryFn: async () => {
      const { data } = await listBursts({ throwOnError: true });
      return data.bursts;
    },
  });

  if (isPending) return <p className="text-slate-400">Loading</p>;
  if (error) return <p className="text-red-400">Backend unavailable</p>;
  if (data.length === 0) {
    return (
      <p className="rounded-lg border border-dashed border-slate-700 p-6 text-slate-400">
        No Bursts yet. Drop photos into the culling/incoming directory of the data volume, then press Scan.
      </p>
    );
  }
  return (
    <div className="flex min-w-0 flex-col gap-4">
      <Link
        to="/culling/review/$number"
        params={{ number: String(firstUnreviewedNumber(data)) }}
        className="inline-flex min-h-11 w-fit items-center gap-1.5 rounded-md bg-emerald-600 px-4 font-medium text-white hover:bg-emerald-500"
      >
        <Play className="h-4 w-4" aria-hidden />
        Review
      </Link>
      <ul className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        {data.map((burst) => (
          <li key={burst.number} className="min-w-0">
            <Link
              to="/culling/review/$number"
              params={{ number: String(burst.number) }}
              className="flex min-h-11 min-w-0 flex-col overflow-hidden rounded-lg border border-slate-800 hover:bg-slate-900"
            >
              <PhotoImage kind="thumbnail" path={burst.coverPhoto} className="aspect-[3/2] w-full" />
              <span className="flex min-w-0 flex-col gap-1 p-3">
                <span className="flex min-w-0 items-baseline justify-between gap-2">
                  <span className="min-w-0 truncate font-medium">Burst {burst.number}</span>
                  <span className="shrink-0 text-sm tabular-nums text-slate-400">
                    {burst.photoCount} {burst.photoCount === 1 ? "Photo" : "Photos"}
                  </span>
                </span>
                <span className="flex min-w-0 items-baseline justify-between gap-2 text-sm">
                  <time dateTime={burst.startedAt} className="min-w-0 truncate text-slate-500">
                    {new Date(burst.startedAt).toLocaleString()}
                  </time>
                  <span className={`shrink-0 ${burst.reviewed ? "text-emerald-400" : "text-slate-400"}`}>
                    {burst.reviewed ? "Reviewed" : "Unreviewed"}
                  </span>
                </span>
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </div>
  );
}

export function Culling() {
  return (
    <div className="flex min-w-0 flex-col gap-6">
      <h1 className="text-2xl font-semibold">Culling</h1>
      <ScanButton />
      <BurstList />
    </div>
  );
}
