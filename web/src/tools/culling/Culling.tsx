import { Link } from "@tanstack/react-router";
import { Play, ScanSearch } from "lucide-react";

import { PhotoImage } from "@/tools/culling/PhotoImage";
import { firstUnreviewedNumber } from "@/tools/culling/lib/firstUnreviewed";
import { scanSummary } from "@/tools/culling/lib/scanSummary";
import { useBursts } from "@/tools/culling/lib/useBursts";
import { useScan, type Scan } from "@/tools/culling/lib/useScan";

function ScanButton({ scan }: { scan: Scan }) {
  const { status } = scan;
  const result = status?.state === "done" ? status.result : undefined;

  return (
    <div className="flex min-w-0 flex-col gap-2">
      <button
        type="button"
        disabled={scan.scanning}
        onClick={scan.start}
        className="inline-flex min-h-11 w-fit items-center gap-1.5 rounded-md bg-sky-600 px-4 font-medium text-white hover:bg-sky-500 disabled:opacity-60"
      >
        <ScanSearch className="h-4 w-4" aria-hidden />
        {scan.scanning ? "Scanning" : "Scan"}
      </button>
      {status?.state === "running" && (
        <p role="status" className="text-sm text-slate-300">
          {status.total > 0 ? `Scanning ${status.processed} of ${status.total} Photos` : "Scanning"}
        </p>
      )}
      {result && (
        <div role="status" className="flex min-w-0 flex-col gap-1 text-sm text-slate-300">
          <p>{scanSummary(result)}</p>
          {result.unreadable.length > 0 && (
            <ul className="flex flex-col gap-1 text-red-400">
              {result.unreadable.map((file) => (
                <li key={file.path} className="min-w-0 truncate" title={`${file.path}: ${file.error}`}>
                  {file.path}: {file.error}
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
      {(scan.startFailed || status?.state === "failed") && (
        <p role="alert" className="text-sm text-red-400">
          Scan failed
        </p>
      )}
    </div>
  );
}

function BurstList({ scanning }: { scanning: boolean }) {
  const { data, error, isPending } = useBursts();

  if (scanning) return <p className="text-slate-400">Previews are being rebuilt</p>;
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
  const scan = useScan();
  return (
    <div className="flex min-w-0 flex-col gap-6">
      <h1 className="text-2xl font-semibold">Culling</h1>
      <ScanButton scan={scan} />
      <BurstList scanning={scan.scanning} />
    </div>
  );
}
