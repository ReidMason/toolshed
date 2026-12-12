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

function Section({ title, tone = "text-slate-300", children }: { title: string; tone?: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-1 px-4 py-3 md:flex-row md:gap-4">
      <dt className="text-slate-400 md:w-32">{title}</dt>
      <dd className={`min-w-0 break-words ${tone}`}>{children}</dd>
    </div>
  );
}

export function ImportSummary({ imp }: { imp: Import }) {
  const ignored = countsLabel(imp.ignored);
  return (
    <dl aria-label="Import summary" className="flex flex-col divide-y divide-slate-800 rounded-lg border border-slate-800 text-sm">
      <Section title="Imported">
        <span className="tabular-nums">
          {imp.mediaCount} Media · {formatSize(imp.totalSize)}
        </span>
        {imp.mediaCount > 0 && <span className="block tabular-nums text-slate-400">{countsLabel(imp.byType)}</span>}
      </Section>
      <Section title="Already stored">
        {imp.skippedCount === 0 ? (
          "None"
        ) : (
          <ul>
            {imp.skipped.map((f) => (
              <li key={f.path}>{f.path}</li>
            ))}
          </ul>
        )}
      </Section>
      <Section title="Ignored">
        <span className="tabular-nums">{ignored || "None"}</span>
      </Section>
      <Section title="Failed" tone={imp.failedCount > 0 ? "text-red-400" : "text-slate-300"}>
        {imp.failedCount === 0 ? (
          "None"
        ) : (
          <ul>
            {imp.failed.map((f) => (
              <li key={f.path}>
                {f.path}: {f.reason}
              </li>
            ))}
          </ul>
        )}
      </Section>
    </dl>
  );
}
