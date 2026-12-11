import type { Import } from "@/api/types.gen";
import { countsLabel } from "@/tools/camera-ingester/lib/summary";
import { formatSize } from "@/tools/files/lib/size";

export function ImportStats({ imp }: { imp: Import }) {
  const ignored = countsLabel(imp.ignored);
  return (
    <span className="flex flex-wrap gap-x-4 text-sm tabular-nums text-slate-400">
      <span>
        {imp.mediaCount} Media · {formatSize(imp.totalSize)}
      </span>
      {imp.mediaCount > 0 && <span className="min-w-0 break-words">{countsLabel(imp.byType)}</span>}
      {ignored && <span className="min-w-0 break-words text-slate-500">Ignored: {ignored}</span>}
    </span>
  );
}

export function StatusBadge({ status }: { status: Import["status"] }) {
  return (
    <span
      className={`w-fit rounded-full px-2 py-0.5 text-xs ${status === "complete" ? "bg-emerald-900/50 text-emerald-300" : "bg-amber-900/50 text-amber-300"}`}
    >
      {status}
    </span>
  );
}
